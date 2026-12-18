package git

import (
	"bufio"
	"strings"
	"testing"
)

func TestPorcelain(t *testing.T) {
	for _, size := range []int{40, 64} {
		hash := strings.Repeat("a", size)
		data := hash + " 1 1 2\nauthor Ada Lovelace\ncommitter Bot\nfilename src.go\n\t" + strings.Repeat("x", 1<<20) + "\n" + hash + " 2 2\n\t\n"
		got, err := parsePorcelain(bufio.NewReaderSize(strings.NewReader(data), 128))
		if err != nil {
			t.Fatal(err)
		}
		if len(got.Commits) != 1 || got.Lines[hash] != 2 || got.Commits[hash].Author != "Ada Lovelace" || got.Commits[hash].Committer != "Bot" {
			t.Fatalf("unexpected attribution: %+v", got)
		}
	}
}

func TestMalformedBlame(t *testing.T) {
	header := strings.Repeat("b", 40) + " 1 1 1\n"
	for _, data := range []string{"bad hash\n", "\tcontent\n", header, header + header, header + "author A\ncommitter B\n\tpartial", header + "\tline\n\tmore\n"} {
		if _, err := parsePorcelain(bufio.NewReader(strings.NewReader(data))); err == nil {
			t.Errorf("accepted incomplete blame: %q", data)
		}
	}
}
