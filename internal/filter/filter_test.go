package filter

import "testing"

func TestMatch(t *testing.T) {
	f, err := New([]string{"src/*_test.go"}, []string{"src/*"})
	if err != nil {
		t.Fatal(err)
	}
	f.RequireExtensions([]string{".go", ".md"})
	f.RequireExtensions([]string{".go", ".js"})
	for path, want := range map[string]bool{
		"src/main.go":      true,
		"src/main_test.go": false,
		"src/readme.md":    false,
		"src/main.js":      false,
		"other/main.go":    false,
		"src/more/main.go": false,
	} {
		if f.Match(path) != want {
			t.Errorf("match %q: want %v", path, want)
		}
	}
	if _, err := New(nil, []string{"["}); err == nil {
		t.Fatal("invalid glob accepted")
	}
}
