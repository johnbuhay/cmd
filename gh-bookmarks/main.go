// Command gh-bookmarks writes a browser bookmarks file of an owner's GitHub
// repositories and the repositories you have starred.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"regexp"
	"time"

	"golang.org/x/term"
)

const usage = `Usage: gh-bookmarks [flags] [owner]

Writes a browser bookmarks file listing the repositories of an owner (a user or
an organization; default: you) and the repositories you have starred. You are
asked for a GitHub token on first use; it is kept in the macOS Keychain or the
Linux session keyring.

Flags:
`

var ownerPattern = regexp.MustCompile(`^[A-Za-z0-9_][A-Za-z0-9_-]*$`)

type options struct {
	owner      string
	output     string
	resetToken bool
	timeout    time.Duration
}

func parseArgs(args []string, stderr io.Writer) (options, error) {
	var o options
	fs := flag.NewFlagSet("gh-bookmarks", flag.ContinueOnError)
	fs.SetOutput(io.Discard) // main reports errors once
	fs.StringVar(&o.output, "o", "bookmarks.html", "`file` to write")
	fs.BoolVar(&o.resetToken, "reset-token", false, "ask for a new token and replace the stored one")
	fs.DurationVar(&o.timeout, "timeout", 30*time.Second, "time limit for each GitHub request")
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
func run(ctx context.Context, o options, store tokenStore, prompt promptFunc, baseURL string, log io.Writer) error {
	client := &client{base: baseURL, http: &http.Client{Timeout: o.timeout}}

	login, err := authenticate(ctx, client, store, prompt, o.resetToken, log)
	if err != nil {
		return err
	}
	owned, err := client.ownedRepos(ctx, o.owner, login)
	if err != nil {
		return fmt.Errorf("listing repositories: %w", err)
	}
	starred, err := client.starredRepos(ctx)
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

// readToken asks for a token without echoing it.
func readToken() (string, error) {
	fd := int(os.Stdin.Fd())
	if !term.IsTerminal(fd) {
		return "", errors.New("a token is needed and standard input is not a terminal: run gh-bookmarks interactively once")
	}
	fmt.Fprint(os.Stderr, "Enter your GitHub access token: ")
	b, err := term.ReadPassword(fd)
	fmt.Fprintln(os.Stderr)
	return string(b), err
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
	store, err := newTokenStore()
	if err == nil {
		err = run(context.Background(), o, store, readToken, "https://api.github.com", os.Stderr)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "gh-bookmarks:", err)
		os.Exit(1)
	}
}
