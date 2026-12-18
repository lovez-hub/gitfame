package git

import (
	"bufio"
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os/exec"
	"path/filepath"
	"strings"
)

type Commit struct {
	Hash      string
	Author    string
	Committer string
}

type FileBlame struct {
	Commits map[string]*Commit
	Lines   map[string]int
}

type Repository struct {
	dir string
}

func Open(ctx context.Context, dir string) (*Repository, error) {
	repo := &Repository{dir: dir}
	up, err := repo.output(ctx, "rev-parse", "--show-cdup")
	if err != nil {
		return nil, err
	}
	if parent := strings.TrimSpace(string(up)); parent != "" {
		root, err := filepath.EvalSymlinks(dir)
		if err != nil {
			return nil, err
		}
		repo.dir = filepath.Join(root, parent)
	}
	return repo, nil
}

func (r *Repository) command(ctx context.Context, args ...string) *exec.Cmd {
	cmd := exec.CommandContext(ctx, "git", args...)
	cmd.Dir = r.dir
	return cmd
}

func (r *Repository) output(ctx context.Context, args ...string) ([]byte, error) {
	var stderr bytes.Buffer
	cmd := r.command(ctx, args...)
	cmd.Stderr = &stderr

	out, err := cmd.Output()
	if err != nil {
		if msg := strings.TrimSpace(stderr.String()); msg != "" {
			return nil, fmt.Errorf("git %s: %w: %s", args[0], err, msg)
		}
		return nil, fmt.Errorf("git %s: %w", args[0], err)
	}
	return out, nil
}

func (r *Repository) ResolveCommit(ctx context.Context, revision string) (string, error) {
	out, err := r.output(ctx, "rev-parse", "--verify", "--end-of-options", revision+"^{commit}")
	if err != nil {
		return "", fmt.Errorf("resolve revision %q: %w", revision, err)
	}
	return strings.TrimSpace(string(out)), nil
}

func (r *Repository) ListFiles(ctx context.Context, commit string) ([]string, error) {
	out, err := r.output(ctx, "ls-tree", "-r", "-z", "--full-tree", commit)
	if err != nil {
		return nil, err
	}

	var files []string
	for entry := range bytes.SplitSeq(out, []byte{0}) {
		header, name, ok := bytes.Cut(entry, []byte{'\t'})
		if ok && bytes.Contains(header, []byte(" blob ")) {
			files = append(files, string(name))
		}
	}
	return files, nil
}

func (r *Repository) Blame(ctx context.Context, commit, file string) (*FileBlame, error) {
	cmd := r.command(ctx, "blame", "--porcelain", commit, "--", file)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return nil, err
	}
	if err := cmd.Start(); err != nil {
		return nil, err
	}

	blame, parseErr := parsePorcelain(bufio.NewReader(stdout))
	if parseErr != nil {
		_ = stdout.Close()
	}
	waitErr := cmd.Wait()
	if ctx.Err() != nil {
		return nil, ctx.Err()
	}
	if parseErr != nil {
		return nil, fmt.Errorf("parse blame of %q: %w", file, parseErr)
	}
	if waitErr != nil {
		return nil, fmt.Errorf("git blame %q: %w: %s", file, waitErr, strings.TrimSpace(stderr.String()))
	}

	if len(blame.Lines) == 0 {
		last, err := r.lastCommit(ctx, commit, file)
		if err != nil {
			return nil, err
		}
		blame.Commits[last.Hash] = last
		blame.Lines[last.Hash] = 0
	}
	return blame, nil
}

func (r *Repository) lastCommit(ctx context.Context, commit, file string) (*Commit, error) {
	out, err := r.output(ctx, "--literal-pathspecs", "log", "-1", "--no-show-signature", "--no-notes", "--format=%H%x00%aN%x00%cN", commit, "--", file)
	if err != nil {
		return nil, err
	}

	fields := strings.Split(strings.TrimSuffix(string(out), "\n"), "\x00")
	if len(fields) != 3 {
		return nil, fmt.Errorf("unexpected git log output for %s: %q", file, out)
	}
	return &Commit{Hash: fields[0], Author: fields[1], Committer: fields[2]}, nil
}

func parsePorcelain(r *bufio.Reader) (*FileBlame, error) {
	blame := &FileBlame{
		Commits: make(map[string]*Commit),
		Lines:   make(map[string]int),
	}

	var current *Commit
	for {
		first, err := r.Peek(1)
		if errors.Is(err, io.EOF) {
			if current != nil {
				return nil, io.ErrUnexpectedEOF
			}
			return blame, nil
		}
		if err != nil {
			return nil, err
		}

		if first[0] == '\t' {
			if current == nil {
				return nil, errors.New("content line before commit header")
			}
			for {
				_, err = r.ReadSlice('\n')
				if err != bufio.ErrBufferFull {
					break
				}
			}
			if err != nil {
				return nil, fmt.Errorf("incomplete content line: %w", err)
			}
			blame.Lines[current.Hash]++
			current = nil
			continue
		}

		line, err := r.ReadString('\n')
		if err != nil {
			return nil, fmt.Errorf("incomplete metadata: %w", err)
		}
		key, value, _ := strings.Cut(strings.TrimSuffix(line, "\n"), " ")
		switch {
		case isHash(key):
			if current != nil {
				return nil, errors.New("missing content after commit header")
			}
			current = blame.Commits[key]
			if current == nil {
				current = &Commit{Hash: key}
				blame.Commits[key] = current
			}
		case current == nil:
			return nil, errors.New("expected commit header")
		case key == "author":
			current.Author = value
		case key == "committer":
			current.Committer = value
		}
	}
}

func isHash(s string) bool {
	return (len(s) == 40 || len(s) == 64) && strings.Trim(s, "0123456789abcdef") == ""
}
