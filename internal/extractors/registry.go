package extractors

import (
	"fmt"
	"strings"
)

// ExtractorsRegistry normalizes source codes because metadata can vary in case or padding.
type ExtractorsRegistry struct {
	extractors map[string]Extractor
}

func NewRegistry() *ExtractorsRegistry {
	return &ExtractorsRegistry{
		extractors: make(map[string]Extractor),
	}
}

func (r *ExtractorsRegistry) Register(name string, e Extractor) {
	r.extractors[strings.ToUpper(strings.TrimSpace(name))] = e
}

func (r *ExtractorsRegistry) Get(name string) (Extractor, error) {
	e, ok := r.extractors[strings.ToUpper(strings.TrimSpace(name))]
	if !ok {
		return nil, fmt.Errorf("unknown extractor %s", name)
	}

	return e, nil
}
