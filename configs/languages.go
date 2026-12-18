package configs

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"strings"
)

//go:embed language_extensions.json
var languageExtensions []byte

type language struct {
	Name       string   `json:"name"`
	Type       string   `json:"type"`
	Extensions []string `json:"extensions"`
}

func LanguageExtensions(languages []string) (extensions, unknown []string, err error) {
	var all []language
	if err := json.Unmarshal(languageExtensions, &all); err != nil {
		return nil, nil, fmt.Errorf("parse language extensions: %w", err)
	}

	byName := make(map[string][]string, len(all))
	for _, l := range all {
		byName[strings.ToLower(l.Name)] = l.Extensions
	}

	for _, name := range languages {
		exts, ok := byName[strings.ToLower(name)]
		if !ok {
			unknown = append(unknown, name)
			continue
		}
		extensions = append(extensions, exts...)
	}
	return extensions, unknown, nil
}
