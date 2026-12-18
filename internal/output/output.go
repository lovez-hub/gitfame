package output

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"io"
	"strconv"
	"text/tabwriter"

	"github.com/lovez-hub/gitfame/internal/fame"
)

type Format string

const (
	FormatTabular   Format = "tabular"
	FormatCSV       Format = "csv"
	FormatJSON      Format = "json"
	FormatJSONLines Format = "json-lines"
)

var header = []string{"Name", "Lines", "Commits", "Files"}

func Write(w io.Writer, format Format, stats []fame.AuthorStats) error {
	switch format {
	case FormatTabular:
		return writeTabular(w, stats)
	case FormatCSV:
		return writeCSV(w, stats)
	case FormatJSON:
		return writeJSON(w, stats)
	case FormatJSONLines:
		return writeJSONLines(w, stats)
	default:
		return fmt.Errorf("unknown format %q", format)
	}
}

func row(s fame.AuthorStats) []string {
	return []string{s.Name, strconv.Itoa(s.Lines), strconv.Itoa(s.Commits), strconv.Itoa(s.Files)}
}

func writeTabular(w io.Writer, stats []fame.AuthorStats) error {
	tw := tabwriter.NewWriter(w, 0, 0, 1, ' ', 0)
	if _, err := fmt.Fprintf(tw, "%s\t%s\t%s\t%s\n", header[0], header[1], header[2], header[3]); err != nil {
		return err
	}
	for _, s := range stats {
		if _, err := fmt.Fprintf(tw, "%s\t%d\t%d\t%d\n", s.Name, s.Lines, s.Commits, s.Files); err != nil {
			return err
		}
	}
	return tw.Flush()
}

func writeCSV(w io.Writer, stats []fame.AuthorStats) error {
	cw := csv.NewWriter(w)
	if err := cw.Write(header); err != nil {
		return err
	}
	for _, s := range stats {
		if err := cw.Write(row(s)); err != nil {
			return err
		}
	}
	cw.Flush()
	return cw.Error()
}

func writeJSON(w io.Writer, stats []fame.AuthorStats) error {
	data, err := json.Marshal(stats)
	if err != nil {
		return err
	}
	_, err = fmt.Fprintln(w, string(data))
	return err
}

func writeJSONLines(w io.Writer, stats []fame.AuthorStats) error {
	enc := json.NewEncoder(w)
	for _, s := range stats {
		if err := enc.Encode(s); err != nil {
			return err
		}
	}
	return nil
}
