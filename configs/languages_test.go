package configs

import (
	"slices"
	"testing"
)

func TestLanguageExtensions(t *testing.T) {
	exts, unknown, err := LanguageExtensions([]string{"gO", "Python", "no-such-language"})
	if err != nil || !slices.Contains(exts, ".go") || !slices.Contains(exts, ".py") || !slices.Equal(unknown, []string{"no-such-language"}) {
		t.Fatalf("extensions=%v unknown=%v err=%v", exts, unknown, err)
	}
}
