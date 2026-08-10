package tool

import (
	"fmt"
	"strings"
	"sync"
)

type Registry struct {
	mu    sync.RWMutex
	tools map[string]Tool
}

var DefaultRegistry = NewRegistry()

func NewRegistry() *Registry {
	r := &Registry{
		tools: make(map[string]Tool),
	}
	r.Register(NewNodeTool())
	r.Register(NewJavaTool())
	r.Register(NewDotnetTool())
	r.Register(NewGoTool())
	r.Register(NewPythonTool())
	return r
}

func (r *Registry) Register(t Tool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.tools[strings.ToLower(t.Name())] = t
}

func (r *Registry) Get(name string) (Tool, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	nameLower := strings.ToLower(name)
	if t, ok := r.tools[nameLower]; ok {
		return t, nil
	}

	for _, t := range r.tools {
		for _, alias := range t.Aliases() {
			if strings.EqualFold(alias, nameLower) {
				return t, nil
			}
		}
	}

	return nil, fmt.Errorf("tool '%s' is not supported by splsh", name)
}

func (r *Registry) ListSupported() []string {
	r.mu.RLock()
	defer r.mu.RUnlock()

	var result []string
	for name := range r.tools {
		result = append(result, name)
	}
	return result
}
