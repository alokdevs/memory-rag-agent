package tools

type Tool interface {
	Name() string
	Run(string) (string, error)
}

type Registry struct {
	tools map[string]Tool
}

func NewRegistry() *Registry {
	r := &Registry{
		tools: map[string]Tool{},
	}
	r.tools["calculator"] = Calculator{}

	return r
}

func (r *Registry) Get(
	name string,
) (Tool, bool) {
	t, ok := r.tools[name]
	return t, ok
}
