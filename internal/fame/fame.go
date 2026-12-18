package fame

import (
	"cmp"
	"slices"

	"github.com/lovez-hub/gitfame/internal/git"
)

type OrderBy string

const (
	OrderByLines   OrderBy = "lines"
	OrderByCommits OrderBy = "commits"
	OrderByFiles   OrderBy = "files"
)

type AuthorStats struct {
	Name    string `json:"name"`
	Lines   int    `json:"lines"`
	Commits int    `json:"commits"`
	Files   int    `json:"files"`
}

type author struct {
	lines   int
	files   int
	commits map[string]struct{}
}

type Accumulator struct {
	useCommitter bool
	authors      map[string]*author
}

func NewAccumulator(useCommitter bool) *Accumulator {
	return &Accumulator{
		useCommitter: useCommitter,
		authors:      make(map[string]*author),
	}
}

func (a *Accumulator) name(c *git.Commit) string {
	if a.useCommitter {
		return c.Committer
	}
	return c.Author
}

func (a *Accumulator) Add(blame *git.FileBlame) {
	touched := make(map[string]struct{})
	for hash, lines := range blame.Lines {
		name := a.name(blame.Commits[hash])

		au, ok := a.authors[name]
		if !ok {
			au = &author{commits: make(map[string]struct{})}
			a.authors[name] = au
		}
		au.lines += lines
		au.commits[hash] = struct{}{}
		touched[name] = struct{}{}
	}

	for name := range touched {
		a.authors[name].files++
	}
}

func (a *Accumulator) Stats(order OrderBy) []AuthorStats {
	stats := make([]AuthorStats, 0, len(a.authors))
	for name, au := range a.authors {
		stats = append(stats, AuthorStats{
			Name:    name,
			Lines:   au.lines,
			Commits: len(au.commits),
			Files:   au.files,
		})
	}

	slices.SortFunc(stats, func(x, y AuthorStats) int {
		if c := slices.Compare(sortKey(y, order), sortKey(x, order)); c != 0 {
			return c
		}
		return cmp.Compare(x.Name, y.Name)
	})
	return stats
}

func sortKey(s AuthorStats, order OrderBy) []int {
	switch order {
	case OrderByCommits:
		return []int{s.Commits, s.Lines, s.Files}
	case OrderByFiles:
		return []int{s.Files, s.Lines, s.Commits}
	default:
		return []int{s.Lines, s.Commits, s.Files}
	}
}
