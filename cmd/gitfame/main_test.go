package main

import (
	"bytes"
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func repository(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	runGit := func(name string, args ...string) {
		t.Helper()
		cmd := exec.CommandContext(t.Context(), "git", args...)
		cmd.Dir = root
		cmd.Env = append(os.Environ(),
			"GIT_CONFIG_GLOBAL="+os.DevNull, "GIT_CONFIG_NOSYSTEM=1",
			"GIT_AUTHOR_NAME="+name, "GIT_AUTHOR_EMAIL=author@example.org",
			"GIT_COMMITTER_NAME=Release Bot", "GIT_COMMITTER_EMAIL=bot@example.org")
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %s (%v)", args, out, err)
		}
	}
	write := func(name, data string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(root, name), []byte(data), 0600); err != nil {
			t.Fatal(err)
		}
	}
	runGit("Alice", "init", "-q")
	if err := os.Mkdir(filepath.Join(root, "sub"), 0700); err != nil {
		t.Fatal(err)
	}
	write("sub/two words.go", "first\nsecond\n")
	write("[x].md", "")
	runGit("Alice", "add", ".")
	runGit("Alice", "commit", "-qm", "Initial")
	write("sub/two words.go", "first\nsecond\nthird")
	write("x.md", "notes\n")
	runGit("Bob", "add", ".")
	runGit("Bob", "commit", "-qm", "Extend")
	write("x.md", "local\nchanges\n")
	return root
}

func executeArgs(ctx context.Context, args ...string) (string, string, error) {
	var stdout, stderr bytes.Buffer
	cmd := newCommand()
	cmd.SetArgs(args)
	cmd.SetOut(&stdout)
	cmd.SetErr(&stderr)
	err := cmd.ExecuteContext(ctx)
	return stdout.String(), stderr.String(), err
}

func TestStatistics(t *testing.T) {
	root := repository(t)
	for _, tc := range []struct {
		name, path string
		flags      []string
		want       string
	}{
		{"from nested directory", filepath.Join(root, "sub"), nil, "Alice,2,1,2\nBob,2,1,2\n"},
		{"committer", root, []string{"--use-committer"}, "Release Bot,4,2,3\n"},
		{"revision", root, []string{"--revision=HEAD~1"}, "Alice,2,1,2\n"},
		{"empty file", root, []string{"--extensions=.md", "--exclude=x.md"}, "Alice,0,1,1\n"},
		{"filters", root, []string{"--languages=Go", "--restrict-to=sub/*"}, "Alice,2,1,1\nBob,1,1,1\n"},
		{"empty selection", root, []string{"--languages=Go", "--extensions=.rs"}, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			args := []string{"--repository", tc.path, "--format=csv", "--progress"}
			stdout, stderr, err := executeArgs(t.Context(), append(args, tc.flags...)...)
			if err != nil || stdout != "Name,Lines,Commits,Files\n"+tc.want {
				t.Fatalf("stdout=%q, stderr=%q, error=%v", stdout, stderr, err)
			}
			if tc.want != "" && !strings.Contains(stderr, "blamed") {
				t.Fatalf("progress missing: %q", stderr)
			}
		})
	}
	data, err := os.ReadFile(filepath.Join(root, "x.md"))
	if err != nil || string(data) != "local\nchanges\n" {
		t.Fatalf("working copy changed: %q, %v", data, err)
	}
}

func TestErrors(t *testing.T) {
	root := repository(t)
	for _, arg := range []string{"--format=xml", "--order-by=count", "--jobs=0", "--exclude=[", "--revision=--help"} {
		stdout, stderr, err := executeArgs(t.Context(), "--repository", root, arg)
		if err == nil || stdout != "" || stderr == "" {
			t.Errorf("%s: stdout=%q, stderr=%q, err=%v", arg, stdout, stderr, err)
		}
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	stdout, _, err := executeArgs(ctx, "--repository", root)
	if !errors.Is(err, context.Canceled) || stdout != "" {
		t.Fatalf("stdout=%q, error=%v", stdout, err)
	}
}

func TestMailmapAppliesToEmptyFiles(t *testing.T) {
	root := repository(t)
	data := "Alice A <ada@example.org> Alice <author@example.org>\n"
	if err := os.WriteFile(filepath.Join(root, ".mailmap"), []byte(data), 0600); err != nil {
		t.Fatal(err)
	}
	out, stderr, err := executeArgs(t.Context(), "--repository", root, "--revision=HEAD~1", "--format=csv")
	if err != nil || out != "Name,Lines,Commits,Files\nAlice A,2,1,2\n" {
		t.Fatalf("stdout=%q, stderr=%q, error=%v", out, stderr, err)
	}
}
