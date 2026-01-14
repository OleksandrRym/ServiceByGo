package llm

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io/ioutil"
	"net/http"
)

const (
	OLLAMA_URL        = "http://localhost:11434/v1/completions"
	OLLAMA_MODEL      = "qwen3:8b"
	OLLAMA_PROMPT     = "write ukrainian alphabet letter by letter"
	OLLAMA_MAX_TOKENS = 500
)

type OllamaServiceImpl struct {
}

func (s *OllamaServiceImpl) AskQuestions() (string, error) {
	requestData := map[string]interface{}{
		"model":      OLLAMA_MODEL,
		"prompt":     OLLAMA_PROMPT,
		"max_tokens": OLLAMA_MAX_TOKENS,
	}

	payload, err := json.Marshal(requestData)
	if err != nil {
		return "", err
	}

	resp, err := http.Post(OLLAMA_URL, "application/json", bytes.NewBuffer(payload))
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	body, err := ioutil.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}

	var ollamaResp OllamaResponse
	if err := json.Unmarshal(body, &ollamaResp); err != nil {
		return "", err
	}

	if len(ollamaResp.Choices) == 0 {
		return "", fmt.Errorf("no choices returned")
	}

	return ollamaResp.Choices[0].Text, nil
}

type OllamaResponse struct {
	Choices []struct {
		Text string `json:"text"`
	} `json:"choices"`
}
