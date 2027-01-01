package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

const goodToken = "good_token"

type memStore struct {
	token            string
	loadErr, saveErr error
	saved            []string
}

func (m *memStore) Load() (string, error) {
	if m.loadErr != nil {
		return "", m.loadErr
	}
	if m.token == "" {
		return "", errNoToken
	}
	return m.token, nil
}

func (m *memStore) Save(t string) error {
	if m.saveErr != nil {
		return m.saveErr
	}
	m.token = t
	m.saved = append(m.saved, t)
	return nil
}

func typed(token string) promptFunc { return func() (string, error) { return token, nil } }

func noPrompt(t *testing.T) promptFunc {
	return func() (string, error) {
		t.Error("prompted for a token")
		return "", errors.New("unexpected prompt")
	}
}

func repoJSON(owner, name string) string {
	return fmt.Sprintf(`{"full_name":"%s/%s","html_url":"https://github.com/%[1]s/%[2]s","owner":{"html_url":"https://github.com/%[1]s"}}`, owner, name)
}

// fakeGitHub serves responses by path and records the requests that arrive.
func fakeGitHub(t *testing.T, routes map[string]string) (*httptest.Server, *[]string) {
	t.Helper()
	var seen []string
	var srv *httptest.Server
	srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		seen = append(seen, r.URL.RequestURI())
		if r.Header.Get("Authorization") != "Bearer "+goodToken {
			w.WriteHeader(http.StatusUnauthorized)
			fmt.Fprint(w, `{"message":"Bad credentials"}`)
			return
		}
		key := r.URL.Path
		if p := r.URL.Query().Get("page"); p != "" {
			key += "#" + p
		}
		body, ok := routes[key]
		if !ok {
			w.WriteHeader(http.StatusNotFound)
			fmt.Fprint(w, `{"message":"Not Found"}`)
			return
		}
		if _, more := routes[r.URL.Path+"#2"]; more && r.URL.Query().Get("page") == "" {
			w.Header().Set("Link", fmt.Sprintf(`<%s%s?page=2>; rel="next"`, srv.URL, r.URL.Path))
		}
		fmt.Fprint(w, body)
	}))
	t.Cleanup(srv.Close)
	return srv, &seen
}

func routes() map[string]string {
	return map[string]string{
		"/user":         `{"login":"me"}`,
		"/user/repos":   "[" + repoJSON("me", "private") + "]",
		"/user/repos#2": "[" + repoJSON("me", "second-page") + "]",
		"/user/starred": "[" + repoJSON("me", "private") + "," + repoJSON("them", "starred") + "]",
	}
}

func opts(t *testing.T, owner string) options {
	return options{owner: owner, output: filepath.Join(t.TempDir(), "out.html"), timeout: 5 * time.Second}
}

func TestRunWritesOwnAndStarred(t *testing.T) {
	srv, seen := fakeGitHub(t, routes())
	o := opts(t, "")
	if err := run(context.Background(), o, &memStore{token: goodToken}, noPrompt(t), srv.URL, io.Discard); err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(o.output)
	if err != nil {
		t.Fatal(err)
	}
	got := string(b)
	for _, want := range []string{"<!DOCTYPE NETSCAPE-Bookmark-file-1>", ">me/second-page</A>", ">them/starred</A>", "<H3>github.com/them</H3>"} {
		if !strings.Contains(got, want) {
			t.Errorf("output lacks %q:\n%s", want, got)
		}
	}
	if n := strings.Count(got, ">me/private</A>"); n != 1 {
		t.Errorf("me/private appears %d times, want 1", n)
	}
	if !strings.Contains(strings.Join(*seen, " "), "/user/repos?affiliation=owner&per_page=100") {
		t.Errorf("owned repositories not requested from /user/repos: %v", *seen)
	}
	info, err := os.Stat(o.output)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0o600 {
		t.Errorf("mode = %v, want -rw-------", info.Mode().Perm())
	}
}

func TestOwnerEndpoint(t *testing.T) {
	for _, tc := range []struct{ owner, account, want string }{
		{"ME", "", "/user/repos"},
		{"acme", `{"type":"Organization"}`, "/orgs/acme/repos"},
		{"them", `{"type":"User"}`, "/users/them/repos"},
	} {
		r := routes()
		if tc.account != "" {
			r["/users/"+tc.owner] = tc.account
			r[tc.want] = "[]"
		}
		srv, seen := fakeGitHub(t, r)
		if err := run(context.Background(), opts(t, tc.owner), &memStore{token: goodToken}, noPrompt(t), srv.URL, io.Discard); err != nil {
			t.Fatalf("%s: %v", tc.owner, err)
		}
		if !strings.Contains(strings.Join(*seen, " "), tc.want+"?") {
			t.Errorf("%s: requests %v, want %s", tc.owner, *seen, tc.want)
		}
	}
}

func TestTokens(t *testing.T) {
	for _, tc := range []struct {
		name    string
		store   *memStore
		prompt  string // "" means no prompt is allowed
		reset   bool
		wantErr string
		want    string // stored token afterwards
	}{
		{name: "first run", store: &memStore{}, prompt: " " + goodToken + "\n", want: goodToken},
		{name: "rejected stored token is replaced", store: &memStore{token: "old"}, prompt: goodToken, want: goodToken},
		{name: "reset", store: &memStore{token: "old"}, prompt: goodToken, reset: true, want: goodToken},
		{name: "bad typed token", store: &memStore{token: "old"}, prompt: "bad", reset: true, wantErr: "nothing was stored", want: "old"},
		{name: "blank typed token", store: &memStore{}, prompt: "  ", wantErr: "nothing was stored"},
		{name: "quote in token", store: &memStore{}, prompt: `a" -A`, wantErr: "nothing was stored"},
		{name: "unreadable store", store: &memStore{token: "old", loadErr: errors.New("locked")}, wantErr: "locked", want: "old"},
		{name: "save fails", store: &memStore{saveErr: errors.New("denied")}, prompt: goodToken, wantErr: "denied"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			srv, _ := fakeGitHub(t, routes())
			prompt := noPrompt(t)
			if tc.prompt != "" {
				prompt = typed(tc.prompt)
			}
			_, err := authenticate(context.Background(), &client{base: srv.URL, http: srv.Client()}, tc.store, prompt, tc.reset, io.Discard)
			if tc.wantErr == "" && err != nil {
				t.Fatal(err)
			}
			if tc.wantErr != "" && (err == nil || !strings.Contains(err.Error(), tc.wantErr)) {
				t.Fatalf("error = %v, want %q", err, tc.wantErr)
			}
			if tc.store.token != tc.want {
				t.Errorf("stored %q, want %q", tc.store.token, tc.want)
			}
		})
	}
}

func TestFailureLeavesOldFile(t *testing.T) {
	r := routes()
	delete(r, "/user/starred")
	srv, _ := fakeGitHub(t, r)
	o := opts(t, "")
	if err := os.WriteFile(o.output, []byte("old"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := run(context.Background(), o, &memStore{token: goodToken}, noPrompt(t), srv.URL, io.Discard); err == nil {
		t.Fatal("no error")
	}
	if b, _ := os.ReadFile(o.output); string(b) != "old" {
		t.Errorf("file = %q, want it unchanged", b)
	}
}

func TestWriteError(t *testing.T) {
	if err := writeFile(filepath.Join(t.TempDir(), "missing", "out.html"), "x"); err == nil {
		t.Fatal("no error")
	}
	dir := t.TempDir()
	if err := writeFile(dir, "x"); err == nil {
		t.Fatal("writing over a directory: no error")
	}
	if left, _ := filepath.Glob(filepath.Join(filepath.Dir(dir), ".gh-bookmarks-*")); len(left) != 0 {
		t.Errorf("temporary files left: %v", left)
	}
}

func TestNextPageElsewhereIsRefused(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Link", `<https://example.com/next>; rel="next"`)
		fmt.Fprint(w, "[]")
	}))
	defer srv.Close()
	c := &client{base: srv.URL, http: srv.Client()}
	if _, err := c.starredRepos(context.Background()); err == nil || !strings.Contains(err.Error(), "refusing") {
		t.Fatalf("error = %v", err)
	}
}

func TestTimeout(t *testing.T) {
	release := make(chan struct{})
	srv := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { <-release }))
	defer srv.Close()
	defer close(release)
	c := &client{base: srv.URL, http: &http.Client{Timeout: 20 * time.Millisecond}}
	if _, err := c.login(context.Background()); err == nil {
		t.Fatal("no error")
	}
}

func TestEscaping(t *testing.T) {
	r := repo{FullName: "<script>", HTMLURL: "javascript:alert(1)"}
	got, err := renderBookmarks([]repo{r})
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(got, "<script>") || strings.Contains(got, "javascript:") {
		t.Errorf("not escaped:\n%s", got)
	}
}

func TestParseArgs(t *testing.T) {
	o, err := parseArgs([]string{"-o", "x.html", "-reset-token", "acme"}, io.Discard)
	if err != nil || o.owner != "acme" || o.output != "x.html" || !o.resetToken {
		t.Errorf("got %+v, %v", o, err)
	}
	if _, err := parseArgs([]string{"--help"}, io.Discard); !errors.Is(err, flag.ErrHelp) {
		t.Errorf("--help: %v", err)
	}
	for _, args := range [][]string{{"--nope"}, {"a", "b"}, {"acme", "-o", "x"}, {"../x"}, {"-o", ""}, {"-timeout", "0s"}} {
		if _, err := parseArgs(args, io.Discard); err == nil {
			t.Errorf("%q: no error", args)
		}
	}
}

// A failing user lookup must stop the run, not change what is listed.
func TestUserLookupFailure(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("X-RateLimit-Remaining", "0")
		w.Header().Set("X-RateLimit-Reset", "0")
		w.WriteHeader(http.StatusForbidden)
		fmt.Fprint(w, `{"message":"API rate limit exceeded"}`)
	}))
	defer srv.Close()
	o := opts(t, "")
	store := &memStore{token: goodToken}
	err := run(context.Background(), o, store, noPrompt(t), srv.URL, io.Discard)
	if err == nil || !strings.Contains(err.Error(), "rate limit resets at") {
		t.Fatalf("error = %v", err)
	}
	if _, err := os.Stat(o.output); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("a file was written: %v", err)
	}
}
