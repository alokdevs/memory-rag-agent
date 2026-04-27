package token

type Manager struct {
	MaxChars int
}

func New(max int) *Manager {
	return &Manager{
		MaxChars: max,
	}
}

func (t *Manager) ExceedsBudget(s string) bool {
	return len(s) > t.MaxChars
}
