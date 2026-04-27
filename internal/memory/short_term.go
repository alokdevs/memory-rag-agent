package memory

type Message struct {
	Role    string
	Content string
}

type ShortTermMemory struct {
	messages []Message
	maxTurns int
}

func NewShortTermMemory(maxTurns int) *ShortTermMemory {
	return &ShortTermMemory{
		messages: []Message{},
		maxTurns: maxTurns,
	}
}

func (m *ShortTermMemory) Add(role, content string) {

	m.messages = append(
		m.messages,
		Message{
			Role:    role,
			Content: content,
		},
	)

	if len(m.messages) > m.maxTurns {
		m.messages = m.messages[1:]
	}
}

func (m *ShortTermMemory) History() []Message {
	return m.messages
}
