package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

func repoJSON(owner, name string) string {
	return fmt.Sprintf(`{"full_name":"%s/%s","html_url":"https://github.com/%[1]s/%[2]s","owner":{"html_url":"https://github.com/%[1]s"}}`, owner, name)
}

// fakeGH replies by endpoint, the last argument, and records each call. An
// endpoint with no reply fails.
func fakeGH(replies map[string]string) (ghFunc, *[]string) {
	var calls []string
	return func(_ context.Context, args ...string) ([]byte, error) {
		calls = append(calls, strings.Join(args, " "))
		reply, ok := replies[args[len(args)-1]]
		if !ok {
			return nil, errors.New("gh: Not Found (HTTP 404)")
		}
		return []byte(reply), nil
	}, &calls
}

const (
	ownEndpoint     = "user/repos?affiliation=owner&per_page=100"
	starredEndpoint = "user/starred?per_page=100"
)

func replies() map[string]string {
	return map[string]string{
		"user":          `{"login":"me"}`,
		ownEndpoint:     "[[" + repoJSON("me", "private") + "],[" + repoJSON("me", "second-page") + "]]",
		starredEndpoint: "[[" + repoJSON("me", "private") + "," + repoJSON("them", "starred") + "]]",
	}
}

func opts(t *testing.T, owner string) options {
	return options{owner: owner, output: filepath.Join(t.TempDir(), "out.html"), timeout: 5 * time.Second}
}

func TestRunWritesOwnAndStarred(t *testing.T) {
	gh, calls := fakeGH(replies())
	o := opts(t, "")
	if err := run(context.Background(), o, gh, io.Discard); err != nil {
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
	want := "api --hostname github.com --paginate --slurp " + ownEndpoint
	if (*calls)[0] != want {
		t.Errorf("first call = %q, want %q", (*calls)[0], want)
	}
	info, err := os.Stat(o.output)
	if err != nil {
		t.Fatal(err)
	}
	if runtime.GOOS != "windows" && info.Mode().Perm() != 0o600 {
		t.Errorf("mode = %v, want -rw-------", info.Mode().Perm())
	}
}

func TestOwnerEndpoint(t *testing.T) {
	for _, tc := range []struct{ owner, account, want string }{
		{"ME", "", ownEndpoint},
		{"acme", `{"type":"Organization"}`, "orgs/acme/repos?per_page=100"},
		{"them", `{"type":"User"}`, "users/them/repos?per_page=100"},
	} {
		r := replies()
		if tc.account != "" {
			r["users/"+tc.owner] = tc.account
			r[tc.want] = "[[]]"
		}
		gh, calls := fakeGH(r)
		if err := run(context.Background(), opts(t, tc.owner), gh, io.Discard); err != nil {
			t.Fatalf("%s: %v", tc.owner, err)
		}
		if !strings.Contains(strings.Join(*calls, "\n"), "--slurp "+tc.want) {
			t.Errorf("%s: calls %q, want %s", tc.owner, *calls, tc.want)
		}
	}
}

// A failed request must stop the run and leave any older file as it was.
func TestFailureLeavesOldFile(t *testing.T) {
	for _, tc := range []struct{ owner, missing string }{
		{"", ownEndpoint},
		{"", starredEndpoint},
		{"acme", "user"},
	} {
		r := replies()
		delete(r, tc.missing)
		gh, _ := fakeGH(r)
		o := opts(t, tc.owner)
		if err := os.WriteFile(o.output, []byte("old"), 0o600); err != nil {
			t.Fatal(err)
		}
		if err := run(context.Background(), o, gh, io.Discard); err == nil {
			t.Fatalf("without %s: no error", tc.missing)
		}
		if b, _ := os.ReadFile(o.output); string(b) != "old" {
			t.Errorf("without %s: file = %q, want it unchanged", tc.missing, b)
		}
	}
}

// Runs a stand-in gh from PATH, to check what runGH reports.
func TestRunGH(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("the stand-in is a shell script")
	}
	dir := t.TempDir()
	t.Setenv("PATH", dir)
	ctx := context.Background()
	if _, err := runGH(ctx, "api"); err == nil || !strings.Contains(err.Error(), "not installed") {
		t.Errorf("without gh: %v", err)
	}
	script := func(body string) {
		if err := os.WriteFile(filepath.Join(dir, "gh"), []byte("#!/bin/sh\n"+body+"\n"), 0o700); err != nil {
			t.Fatal(err)
		}
	}
	script(`echo "[$1]"`)
	if out, err := runGH(ctx, "api"); err != nil || string(out) != "[api]\n" {
		t.Errorf("success: %q, %v", out, err)
	}
	script("echo 'run gh auth login' >&2; exit 4")
	if _, err := runGH(ctx, "api"); err == nil || !strings.Contains(err.Error(), "run gh auth login") {
		t.Errorf("failure: %v", err)
	}
	script("exec /bin/sleep 5")
	short, cancel := context.WithTimeout(ctx, 50*time.Millisecond)
	defer cancel()
	if _, err := runGH(short, "api"); err == nil || !strings.Contains(err.Error(), "in time") {
		t.Errorf("timeout: %v", err)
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
	o, err := parseArgs([]string{"-o", "x.html", "acme"}, io.Discard)
	if err != nil || o.owner != "acme" || o.output != "x.html" {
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
