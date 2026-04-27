package llm

import (
	"bytes"
	"encoding/json"
	"net/http"
	"os"
)

type Ollama struct {
	url   string
	model string
}

func NewOllama() *Ollama {
	url := os.Getenv("OLLAMA_URL")
	if url == "" {
		url = "http://localhost:11434/api/generate"
	}
	model := os.Getenv("OLLAMA_MODEL")
	if model == "" {
		model = "llama3"
	}
	return &Ollama{
		url:   url,
		model: model,
	}
}

type Request struct {
	Model  string `json:"model"`
	Prompt string `json:"prompt"`
	Stream bool   `json:"stream"`
}

type Response struct {
	Response string `json:"response"`
}

func (o *Ollama) Generate(prompt string) (string, error) {

	reqBody := Request{
		Model:  o.model,
		Prompt: prompt,
		Stream: false,
	}

	b, _ := json.Marshal(reqBody)

	resp, err := http.Post(
		o.url,
		"application/json",
		bytes.NewBuffer(b),
	)

	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	var r Response
	json.NewDecoder(resp.Body).Decode(&r)

	return r.Response, nil
}
