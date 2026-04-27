package rag

import "strings"

type Chunk struct {
	ID     int
	Text   string
	Vector []float64
}

func ChunkText(text string, size int) []Chunk {
	parts := strings.Split(text, "\n")
	var chunks []Chunk
	id := 0
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p == "" {
			continue
		}
		chunks = append(
			chunks,
			Chunk{
				ID:   id,
				Text: p,
			},
		)
		id++
	}
	return chunks
}
