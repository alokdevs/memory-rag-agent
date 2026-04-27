package memory

type Summarizer struct {
	Summary string
}

func NewSummarizer() *Summarizer {
	return &Summarizer{}
}

func (s *Summarizer) Update(history []Message) {

	if len(history) < 4 {
		return
	}

	s.Summary =
		"Conversation summary: user and assistant discussed prior topics."
}
