package llm

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/pgvector/pgvector-go"
)

type OllamaServiceImpl struct {
}
type EmbeddingRequest struct {
	Model  string `json:"model"`
	Prompt string `json:"prompt"`
}

type EmbeddingResponse struct {
	Embedding []float64 `json:"embedding"`
}

func GetEmbedding(text string) ([]float32, error) {
	reqBody, _ := json.Marshal(EmbeddingRequest{
		Model:  "nomic-embed-text",
		Prompt: text,
	})

	resp, err := http.Post("http://localhost:11434/api/embeddings", "application/json", bytes.NewBuffer(reqBody))
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var result EmbeddingResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}

	return toFloat32Slice(result.Embedding), nil
}

func AskLLM(contextText, question string) (string, error) {
	prompt := fmt.Sprintf(`
You are an assistant. Use the context below.

Context:
%s

Question:
%s
`, contextText, question)

	body := map[string]interface{}{
		"model":  "mistral",
		"prompt": prompt,
		"stream": false,
	}

	b, _ := json.Marshal(body)

	resp, err := http.Post("http://localhost:11434/api/generate", "application/json", bytes.NewBuffer(b))
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	var result map[string]interface{}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return "", err
	}

	respText, ok := result["response"].(string)
	if !ok {
		return "", fmt.Errorf("invalid response format from LLM")
	}

	return respText, nil
}

func Search(db *pgxpool.Pool, embedding []float32) ([]string, error) {
	ctx := context.Background()

	vec := pgvector.NewVector(embedding)

	rows, err := db.Query(
		ctx,
		`
		SELECT content
		FROM documents
		ORDER BY embedding <-> $1
		LIMIT 5
		`,
		vec,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var results []string
	for rows.Next() {
		var content string
		if err := rows.Scan(&content); err != nil {
			return nil, err
		}
		results = append(results, content)
	}

	return results, nil
}

func toFloat32Slice(input []float64) []float32 {
	out := make([]float32, len(input))
	for i, v := range input {
		out[i] = float32(v)
	}
	return out
}
