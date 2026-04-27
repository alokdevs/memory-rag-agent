package rag

import (
	"math"
	"sort"
	"strings"
)

func cosine(a, b []float64) float64 {

	n := len(a)

	if len(b) < n {
		n = len(b)
	}

	var dot float64
	var magA float64
	var magB float64

	for i := 0; i < n; i++ {
		dot += a[i] * b[i]
		magA += a[i] * a[i]
		magB += b[i] * b[i]
	}

	if magA == 0 || magB == 0 {
		return 0
	}

	return dot /
		(math.Sqrt(magA) * math.Sqrt(magB))
}

type Retriever struct {
	Chunks []Chunk
}

type ScoredChunk struct {
	Text  string
	Score float64
}

func NewRetriever(text string) *Retriever {
	chunks := ChunkText(text, 100)
	for i := range chunks {
		chunks[i].Vector =
			Embed(chunks[i].Text)
	}

	return &Retriever{
		Chunks: chunks,
	}
}

// Hybrid retrieval: combine semantic similarity with keyword matching
func (r *Retriever) Retrieve(
	query string,
	k int,
) []string {

	qv := Embed(query)

	var scored []ScoredChunk

	for _, c := range r.Chunks {

		// score := cosine(
		// 	qv,
		// 	c.Vector,
		// )
		semantic := cosine(qv, c.Vector)
		keyword := keywordScore(
			query,
			c.Text,
		)
		score := 0.7*semantic + 0.3*keyword
		scored = append(
			scored,
			ScoredChunk{
				Text:  c.Text,
				Score: score,
			},
		)
	}

	sort.Slice(
		scored,
		func(i, j int) bool {
			return scored[i].Score >
				scored[j].Score
		},
	)
	if k > len(scored) {
		k = len(scored)
	}
	var result []string
	for i := 0; i < k; i++ {
		result = append(
			result,
			scored[i].Text,
		)
	}

	return result
}

func keywordScore(
	query, text string,
) float64 {
	terms := strings.Fields(
		strings.ToLower(query),
	)
	doc := strings.ToLower(text)
	score := 0.0
	for _, t := range terms {
		if strings.Contains(
			doc,
			t,
		) {
			score++
		}
	}

	return score
}
