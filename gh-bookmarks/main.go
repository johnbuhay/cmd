// Command gh-bookmarks writes a browser bookmarks file of an owner's GitHub
// repositories and the repositories you have starred.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"regexp"
	"time"
)

const usage = `Usage: gh-bookmarks [flags] [owner]

Writes a browser bookmarks file listing the repositories of an owner (a user or
an organization; default: you) and the repositories you have starred. Requests
go through the GitHub CLI, so run "gh auth login" first.

Flags:
`

var ownerPattern = regexp.MustCompile(`^[A-Za-z0-9_][A-Za-z0-9_-]*$`)

type options struct {
	owner   string
	output  string
	timeout time.Duration
}

func parseArgs(args []string, stderr io.Writer) (options, error) {
	var o options
	fs := flag.NewFlagSet("gh-bookmarks", flag.ContinueOnError)
	fs.SetOutput(io.Discard) // main reports errors once
	fs.StringVar(&o.output, "o", "bookmarks.html", "`file` to write")
	fs.DurationVar(&o.timeout, "timeout", 5*time.Minute, "time limit for the whole run")
	fs.Usage = func() {}
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			fmt.Fprint(stderr, usage)
			fs.SetOutput(stderr)
			fs.PrintDefaults()
		}
		return o, err
	}
	if fs.NArg() > 1 {
		return o, fmt.Errorf("unexpected arguments %q: give one owner, with flags before it", fs.Args()[1:])
	}
	o.owner = fs.Arg(0)
	if o.owner != "" && !ownerPattern.MatchString(o.owner) {
		return o, fmt.Errorf("invalid owner name %q", o.owner)
	}
	if o.output == "" {
		return o, errors.New("-o needs a file name")
	}
	if o.timeout <= 0 {
		return o, errors.New("-timeout must be positive")
	}
	return o, nil
}

// run does everything after argument parsing.
func run(ctx context.Context, o options, gh ghFunc, log io.Writer) error {
	ctx, cancel := context.WithTimeout(ctx, o.timeout)
	defer cancel()

	owned, err := ownedRepos(ctx, gh, o.owner)
	if err != nil {
		return fmt.Errorf("listing repositories: %w", err)
	}
	starred, err := list(ctx, gh, "user/starred?per_page=100")
	if err != nil {
		return fmt.Errorf("listing starred repositories: %w", err)
	}

	repos := unique(append(owned, starred...))
	html, err := renderBookmarks(repos)
	if err != nil {
		return err
	}
	if err := writeFile(o.output, html); err != nil {
		return fmt.Errorf("writing %s: %w", o.output, err)
	}
	fmt.Fprintf(log, "Wrote %d repositories to %s\n", len(repos), o.output)
	return nil
}

func main() {
	o, err := parseArgs(os.Args[1:], os.Stderr)
	if errors.Is(err, flag.ErrHelp) {
		return
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "gh-bookmarks:", err)
		os.Exit(2)
	}
	if err := run(context.Background(), o, runGH, os.Stderr); err != nil {
		fmt.Fprintln(os.Stderr, "gh-bookmarks:", err)
		os.Exit(1)
	}
}
