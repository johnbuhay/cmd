package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// repo is the part of a GitHub repository that a bookmark needs.
type repo struct {
	FullName string `json:"full_name"`
	HTMLURL  string `json:"html_url"`
	Owner    struct {
		HTMLURL string `json:"html_url"`
	} `json:"owner"`
}

// client makes the few read-only GitHub REST calls this tool needs.
type client struct {
	base  string
	token string
	http  *http.Client
}

type apiError struct {
	status  int
	message string
	path    string
}

func (e *apiError) Error() string {
	return fmt.Sprintf("GitHub returned %d for %s: %s", e.status, e.path, e.message)
}

func isUnauthorized(err error) bool {
	var e *apiError
	return errors.As(err, &e) && e.status == http.StatusUnauthorized
}

var nextLink = regexp.MustCompile(`<([^>]*)>;\s*rel="next"`)

// get decodes one response into out and returns the URL of the next page, if any.
func (c *client) get(ctx context.Context, target string, out any) (string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, target, nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("Authorization", "Bearer "+c.token)
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("X-GitHub-Api-Version", "2022-11-28")
	req.Header.Set("User-Agent", "gh-bookmarks")

	res, err := c.http.Do(req)
	if err != nil {
		return "", err
	}
	defer res.Body.Close()

	if res.StatusCode != http.StatusOK {
		var body struct {
			Message string `json:"message"`
		}
		// The status alone is still useful when the body is not JSON.
		_ = json.NewDecoder(res.Body).Decode(&body)
		if reset, err := strconv.ParseInt(res.Header.Get("X-RateLimit-Reset"), 10, 64); err == nil && res.Header.Get("X-RateLimit-Remaining") == "0" {
			body.Message += " (rate limit resets at " + time.Unix(reset, 0).Format(time.RFC1123) + ")"
		}
		return "", &apiError{res.StatusCode, body.Message, req.URL.Path}
	}
	if err := json.NewDecoder(res.Body).Decode(out); err != nil {
		return "", fmt.Errorf("decoding %s: %w", req.URL.Path, err)
	}

	m := nextLink.FindStringSubmatch(res.Header.Get("Link"))
	if m == nil {
		return "", nil
	}
	// The token goes with every request, so never follow a link elsewhere.
	if !strings.HasPrefix(m[1], c.base+"/") {
		return "", fmt.Errorf("refusing next page outside %s: %s", c.base, m[1])
	}
	return m[1], nil
}

func (c *client) list(ctx context.Context, path string, query url.Values) ([]repo, error) {
	query.Set("per_page", "100")
	target := c.base + path + "?" + query.Encode()
	var all []repo
	for target != "" {
		var page []repo
		next, err := c.get(ctx, target, &page)
		if err != nil {
			return nil, err
		}
		all = append(all, page...)
		target = next
	}
	return all, nil
}

// login returns the user name the token belongs to.
func (c *client) login(ctx context.Context) (string, error) {
	var user struct {
		Login string `json:"login"`
	}
	if _, err := c.get(ctx, c.base+"/user", &user); err != nil {
		return "", err
	}
	if user.Login == "" {
		return "", errors.New("GitHub returned no user name")
	}
	return user.Login, nil
}

// ownedRepos lists the repositories of owner, or of the token's user (login)
// when owner is empty. Each kind of owner has its own endpoint, and only some
// of them include private repositories.
func (c *client) ownedRepos(ctx context.Context, owner, login string) ([]repo, error) {
	if owner == "" || strings.EqualFold(owner, login) {
		return c.list(ctx, "/user/repos", url.Values{"affiliation": {"owner"}})
	}
	var account struct {
		Type string `json:"type"`
	}
	if _, err := c.get(ctx, c.base+"/users/"+url.PathEscape(owner), &account); err != nil {
		return nil, err
	}
	kind := "users"
	if account.Type == "Organization" {
		kind = "orgs"
	}
	return c.list(ctx, "/"+kind+"/"+url.PathEscape(owner)+"/repos", url.Values{})
}

func (c *client) starredRepos(ctx context.Context) ([]repo, error) {
	return c.list(ctx, "/user/starred", url.Values{})
}
