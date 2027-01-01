package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"os/exec"
	"strings"
)

// repo is the part of a GitHub repository that a bookmark needs.
type repo struct {
	FullName string `json:"full_name"`
	HTMLURL  string `json:"html_url"`
	Owner    struct {
		HTMLURL string `json:"html_url"`
	} `json:"owner"`
}

// ghFunc runs the GitHub CLI and returns its standard output.
type ghFunc func(ctx context.Context, args ...string) ([]byte, error)

// runGH runs gh, which holds the credentials. Its error text is kept, because
// it says why a request failed and how to sign in.
func runGH(ctx context.Context, args ...string) ([]byte, error) {
	var stdout, stderr strings.Builder
	cmd := exec.CommandContext(ctx, "gh", args...)
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	err := cmd.Run()
	switch {
	case err == nil:
		return []byte(stdout.String()), nil
	case errors.Is(err, exec.ErrNotFound):
		return nil, errors.New("the GitHub CLI (gh) is not installed: see https://cli.github.com")
	case ctx.Err() != nil:
		return nil, fmt.Errorf("gh did not finish in time (see -timeout): %w", ctx.Err())
	}
	return nil, fmt.Errorf("gh %s: %w: %s", strings.Join(args, " "), err, strings.TrimSpace(stderr.String()))
}

// api makes a GET request to github.com with "gh api" and decodes the reply.
func api(ctx context.Context, gh ghFunc, out any, args ...string) error {
	data, err := gh(ctx, append([]string{"api", "--hostname", "github.com"}, args...)...)
	if err != nil {
		return err
	}
	if err := json.Unmarshal(data, out); err != nil {
		return fmt.Errorf("decoding the reply from gh: %w", err)
	}
	return nil
}

// list returns every page of a repository listing.
func list(ctx context.Context, gh ghFunc, endpoint string) ([]repo, error) {
	var pages [][]repo // --slurp wraps the pages in one array
	if err := api(ctx, gh, &pages, "--paginate", "--slurp", endpoint); err != nil {
		return nil, err
	}
	var all []repo
	for _, page := range pages {
		all = append(all, page...)
	}
	return all, nil
}

// ownedRepos lists the repositories of owner, or of the signed-in user when
// owner is empty. Each kind of owner has its own endpoint, and only some of
// them include private repositories.
func ownedRepos(ctx context.Context, gh ghFunc, owner string) ([]repo, error) {
	const own = "user/repos?affiliation=owner&per_page=100"
	if owner == "" {
		return list(ctx, gh, own)
	}
	var user struct {
		Login string `json:"login"`
	}
	if err := api(ctx, gh, &user, "user"); err != nil {
		return nil, err
	}
	if strings.EqualFold(owner, user.Login) {
		return list(ctx, gh, own)
	}
	var account struct {
		Type string `json:"type"`
	}
	if err := api(ctx, gh, &account, "users/"+url.PathEscape(owner)); err != nil {
		return nil, err
	}
	kind := "users"
	if account.Type == "Organization" {
		kind = "orgs"
	}
	return list(ctx, gh, kind+"/"+url.PathEscape(owner)+"/repos?per_page=100")
}
