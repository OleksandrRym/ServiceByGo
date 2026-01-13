package service

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"fmt"
	"io/ioutil"
	"net/http"
	"time"
)

const (
	HOURS             = 24
	TARGET_YEAR       = 2027
	OLLAMA_URL        = "http://localhost:11434/v1/completions"
	OLLAMA_MODEL      = "qwen3:8b"
	OLLAMA_PROMPT     = "Describe this model by 2 sentence"
	OLLAMA_MAX_TOKENS = 500
)

type Service struct {
}

func New() *Service {
	return &Service{}
}

func (s *Service) GetDaysBefore() int64 {
	d := time.Date(TARGET_YEAR, time.January, 1, 0, 0, 0, 0, time.UTC)
	dur := time.Until(d)
	return int64(dur.Hours()) / HOURS
}

func (s *Service) AskQuestions() (string, error) {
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

const (
	host     = "localhost"
	port     = 5432
	user     = "postgres"
	password = "12345"
	dbname   = "local"
)

func GO() {
	psqlInfo := fmt.Sprintf("host=%s port=%d user=%s "+
		"password=%s dbname=%s sslmode=disable",
		host, port, user, password, dbname)
	db, err := sql.Open("postgres", psqlInfo)
	if err != nil {
		panic(err)
	}
	defer db.Close()

	err = db.Ping()
	if err != nil {
		panic(err)
	}

	fmt.Println("Successfully connected!")
}
