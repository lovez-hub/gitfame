package filter

import (
	"fmt"
	"path/filepath"
)

type Filter struct {
	extensions []map[string]struct{}
	exclude    []string
	restrictTo []string
}

func New(exclude, restrictTo []string) (*Filter, error) {
	for _, pattern := range append(append([]string{}, exclude...), restrictTo...) {
		if _, err := filepath.Match(pattern, ""); err != nil {
			return nil, fmt.Errorf("bad glob pattern %q: %w", pattern, err)
		}
	}
	return &Filter{exclude: exclude, restrictTo: restrictTo}, nil
}

func (f *Filter) RequireExtensions(extensions []string) {
	set := make(map[string]struct{}, len(extensions))
	for _, ext := range extensions {
		set[ext] = struct{}{}
	}
	f.extensions = append(f.extensions, set)
}

func (f *Filter) Match(path string) bool {
	ext := filepath.Ext(path)
	for _, set := range f.extensions {
		if _, ok := set[ext]; !ok {
			return false
		}
	}

	if matchAny(f.exclude, path) {
		return false
	}
	return len(f.restrictTo) == 0 || matchAny(f.restrictTo, path)
}

func matchAny(patterns []string, path string) bool {
	for _, pattern := range patterns {
		if ok, _ := filepath.Match(pattern, path); ok {
			return true
		}
	}
	return false
}
