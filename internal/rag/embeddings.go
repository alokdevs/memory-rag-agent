package rag

import (
	"bytes"
	"encoding/json"
	"net/http"
)

type EmbedRequest struct {
	Model  string `json:"model"`
	Prompt string `json:"prompt"`
}

type EmbedResponse struct {
	Embedding []float64 `json:"embedding"`
}

func Embed(text string) []float64 {

	reqBody := EmbedRequest{
		Model:  "nomic-embed-text",
		Prompt: text,
	}

	b, _ := json.Marshal(reqBody)

	resp, err := http.Post(
		"http://localhost:11434/api/embeddings",
		"application/json",
		bytes.NewBuffer(b),
	)
	if err != nil {
		return nil
	}
	defer resp.Body.Close()
	var r EmbedResponse
	json.NewDecoder(
		resp.Body,
	).Decode(&r)

	return r.Embedding
}
