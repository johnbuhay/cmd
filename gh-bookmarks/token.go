package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"regexp"
	"strings"
)

// errNoToken means the store works but holds no token.
var errNoToken = errors.New("no token stored")

// tokenStore keeps one GitHub token.
type tokenStore interface {
	// Load returns errNoToken when nothing is stored. Any other error means the
	// store could not be read and must not be overwritten.
	Load() (string, error)
	Save(token string) error
}

type promptFunc func() (string, error)

// tokenPattern covers GitHub's token formats. It also keeps quotes, spaces and
// newlines out of the command that stores the token on macOS.
var tokenPattern = regexp.MustCompile(`^[A-Za-z0-9_.=-]+$`)

// authenticate sets the client's token and returns the login it belongs to. A
// typed token is stored only after GitHub accepts it.
func authenticate(ctx context.Context, c *client, store tokenStore, prompt promptFunc, reset bool, log io.Writer) (string, error) {
	if !reset {
		token, err := store.Load()
		switch {
		case err == nil:
			c.token = strings.TrimSpace(token)
			login, err := c.login(ctx)
			if !isUnauthorized(err) {
				return login, err
			}
			fmt.Fprintln(log, "GitHub rejected the stored token.")
		case errors.Is(err, errNoToken):
			fmt.Fprintln(log, "No GitHub token is stored.")
		default:
			return "", fmt.Errorf("reading the stored token: %w", err)
		}
	}

	token, err := prompt()
	if err != nil {
		return "", fmt.Errorf("reading the token: %w", err)
	}
	token = strings.TrimSpace(token)
	if !tokenPattern.MatchString(token) {
		return "", errors.New("that is empty or not a GitHub token; nothing was stored")
	}
	c.token = token
	login, err := c.login(ctx)
	if err != nil {
		return "", fmt.Errorf("checking the token (nothing was stored): %w", err)
	}
	if err := store.Save(token); err != nil {
		return "", fmt.Errorf("storing the token: %w", err)
	}
	return login, nil
}
