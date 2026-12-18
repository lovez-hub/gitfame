package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/signal"
	"slices"
	"strings"
	"sync"

	"github.com/spf13/cobra"
	"golang.org/x/sync/errgroup"

	"github.com/lovez-hub/gitfame/configs"
	"github.com/lovez-hub/gitfame/internal/fame"
	"github.com/lovez-hub/gitfame/internal/filter"
	"github.com/lovez-hub/gitfame/internal/git"
	"github.com/lovez-hub/gitfame/internal/output"
)

const defaultJobs = 8

type enumFlag struct {
	value   string
	allowed []string
}

func newEnumFlag(value string, allowed ...string) *enumFlag {
	return &enumFlag{value: value, allowed: allowed}
}

func (e *enumFlag) String() string {
	return e.value
}

func (e *enumFlag) Set(value string) error {
	if !slices.Contains(e.allowed, value) {
		return fmt.Errorf("must be one of: %s", strings.Join(e.allowed, ", "))
	}
	e.value = value
	return nil
}

func (e *enumFlag) Type() string {
	return "string"
}

type options struct {
	repository   string
	revision     string
	orderBy      *enumFlag
	format       *enumFlag
	useCommitter bool
	extensions   []string
	languages    []string
	exclude      []string
	restrictTo   []string
	jobs         int
	progress     bool
}

func newCommand() *cobra.Command {
	opts := &options{
		orderBy: newEnumFlag(string(fame.OrderByLines),
			string(fame.OrderByLines), string(fame.OrderByCommits), string(fame.OrderByFiles)),
		format: newEnumFlag(string(output.FormatTabular),
			string(output.FormatTabular), string(output.FormatCSV), string(output.FormatJSON), string(output.FormatJSONLines)),
	}

	cmd := &cobra.Command{
		Use:          "gitfame",
		Short:        "Show lines, commits and files per author of a git repository",
		Args:         cobra.NoArgs,
		SilenceUsage: true,
		RunE: func(cmd *cobra.Command, _ []string) error {
			return run(cmd.Context(), opts, cmd.OutOrStdout(), cmd.ErrOrStderr())
		},
	}

	flags := cmd.Flags()
	flags.StringVar(&opts.repository, "repository", ".", "path to the git repository")
	flags.StringVar(&opts.revision, "revision", "HEAD", "commit to compute statistics for")
	flags.Var(opts.orderBy, "order-by", "sort key: lines, commits or files")
	flags.BoolVar(&opts.useCommitter, "use-committer", false, "use committer instead of author")
	flags.Var(opts.format, "format", "output format: tabular, csv, json or json-lines")
	flags.StringSliceVar(&opts.extensions, "extensions", nil, "only count files with these extensions, e.g. '.go,.md'")
	flags.StringSliceVar(&opts.languages, "languages", nil, "only count files of these languages, e.g. 'go,markdown'")
	flags.StringSliceVar(&opts.exclude, "exclude", nil, "glob patterns of files to exclude, e.g. 'foo/*,bar/*'")
	flags.StringSliceVar(&opts.restrictTo, "restrict-to", nil, "glob patterns of files to restrict counting to")
	flags.IntVarP(&opts.jobs, "jobs", "j", defaultJobs, "number of concurrent git blame processes")
	flags.BoolVar(&opts.progress, "progress", false, "print progress to stderr")

	return cmd
}

func newFilter(opts *options, stderr io.Writer) (*filter.Filter, error) {
	f, err := filter.New(opts.exclude, opts.restrictTo)
	if err != nil {
		return nil, err
	}

	if len(opts.extensions) > 0 {
		f.RequireExtensions(opts.extensions)
	}

	if len(opts.languages) > 0 {
		extensions, unknown, err := configs.LanguageExtensions(opts.languages)
		if err != nil {
			return nil, err
		}
		for _, language := range unknown {
			_, _ = fmt.Fprintf(stderr, "warning: unknown language %q is ignored\n", language)
		}
		if len(unknown) < len(opts.languages) {
			f.RequireExtensions(extensions)
		}
	}

	return f, nil
}

func run(ctx context.Context, opts *options, stdout, stderr io.Writer) error {
	if opts.jobs < 1 {
		return errors.New("--jobs must be positive")
	}

	f, err := newFilter(opts, stderr)
	if err != nil {
		return err
	}

	repo, err := git.Open(ctx, opts.repository)
	if err != nil {
		return err
	}

	commit, err := repo.ResolveCommit(ctx, opts.revision)
	if err != nil {
		return err
	}

	files, err := repo.ListFiles(ctx, commit)
	if err != nil {
		return err
	}
	files = slices.DeleteFunc(files, func(file string) bool {
		return !f.Match(file)
	})

	var progress io.Writer
	if opts.progress {
		progress = stderr
	}

	acc := fame.NewAccumulator(opts.useCommitter)
	if err := blameAll(ctx, repo, commit, files, opts.jobs, progress, acc); err != nil {
		return err
	}

	return output.Write(stdout, output.Format(opts.format.value), acc.Stats(fame.OrderBy(opts.orderBy.value)))
}

func blameAll(ctx context.Context, repo *git.Repository, commit string, files []string, jobs int, progress io.Writer, acc *fame.Accumulator) error {
	group, workers := errgroup.WithContext(ctx)
	group.SetLimit(min(jobs, len(files)))

	var mu sync.Mutex
	done := 0
	for _, file := range files {
		if workers.Err() != nil {
			break
		}
		group.Go(func() error {
			blame, err := repo.Blame(workers, commit, file)
			if err != nil {
				return err
			}

			mu.Lock()
			defer mu.Unlock()
			acc.Add(blame)
			done++
			if progress != nil {
				_, _ = fmt.Fprintf(progress, "\rblamed %d/%d files", done, len(files))
			}
			return nil
		})
	}

	err := group.Wait()
	if progress != nil && done > 0 {
		_, _ = fmt.Fprintln(progress)
	}
	if err != nil {
		return err
	}
	return ctx.Err()
}

func execute() error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	return newCommand().ExecuteContext(ctx)
}

func main() {
	if err := execute(); err != nil {
		os.Exit(1)
	}
}
