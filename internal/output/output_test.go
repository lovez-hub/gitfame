package output

import (
	"errors"
	"io"
	"strings"
	"testing"

	"github.com/lovez-hub/gitfame/internal/fame"
)

type closedWriter struct{}

func (closedWriter) Write([]byte) (int, error) {
	return 0, io.ErrClosedPipe
}

func TestWrite(t *testing.T) {
	stats := []fame.AuthorStats{{Name: "Li, A", Lines: 5, Commits: 2, Files: 1}}
	object := `{"name":"Li, A","lines":5,"commits":2,"files":1}`
	for format, want := range map[Format]string{
		FormatTabular:   "Name  Lines Commits Files\nLi, A 5     2       1\n",
		FormatCSV:       "Name,Lines,Commits,Files\n\"Li, A\",5,2,1\n",
		FormatJSON:      "[" + object + "]\n",
		FormatJSONLines: object + "\n",
	} {
		var out strings.Builder
		if err := Write(&out, format, stats); err != nil || out.String() != want {
			t.Errorf("%s: got %q with error %v", format, out.String(), err)
		}
		if err := Write(closedWriter{}, format, stats); !errors.Is(err, io.ErrClosedPipe) {
			t.Errorf("%s: error %v, want closed pipe", format, err)
		}
	}
}
