package fame

import (
	"slices"
	"testing"

	"github.com/lovez-hub/gitfame/internal/git"
)

func TestRankAndDeduplicate(t *testing.T) {
	acc := NewAccumulator(false)
	commits := map[string]*git.Commit{
		"a": {Author: "Ana"},
		"b": {Author: "Ben"},
		"c": {Author: "Ben"},
		"d": {Author: "Dee"},
		"e": {Author: "Eve"},
	}
	acc.Add(&git.FileBlame{Commits: commits, Lines: map[string]int{"a": 10, "b": 1, "c": 2, "d": 1, "e": 1}})
	acc.Add(&git.FileBlame{Commits: commits, Lines: map[string]int{"d": 0, "e": 0}})

	ana, ben := AuthorStats{"Ana", 10, 1, 1}, AuthorStats{"Ben", 3, 2, 1}
	dee, eve := AuthorStats{"Dee", 1, 1, 2}, AuthorStats{"Eve", 1, 1, 2}
	for order, want := range map[OrderBy][]AuthorStats{
		OrderByLines:   {ana, ben, dee, eve},
		OrderByCommits: {ben, ana, dee, eve},
		OrderByFiles:   {dee, eve, ana, ben},
	} {
		if got := acc.Stats(order); !slices.Equal(got, want) {
			t.Errorf("%s: got %v, want %v", order, got, want)
		}
	}
}
