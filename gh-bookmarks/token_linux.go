package main

import (
	"errors"
	"fmt"

	"golang.org/x/sys/unix"
)

// keyringStore keeps the token as a "user" key in the session keyring.
type keyringStore struct{ description string }

func newTokenStore() (tokenStore, error) {
	return keyringStore{description: "gh-bookmarks:token"}, nil
}

func (s keyringStore) Load() (string, error) {
	id, err := unix.KeyctlSearch(unix.KEY_SPEC_SESSION_KEYRING, "user", s.description, 0)
	if errors.Is(err, unix.ENOKEY) || errors.Is(err, unix.EKEYEXPIRED) || errors.Is(err, unix.EKEYREVOKED) {
		return "", errNoToken
	}
	if err != nil {
		return "", fmt.Errorf("searching the session keyring: %w", err)
	}
	buf := make([]byte, 4096)
	n, err := unix.KeyctlBuffer(unix.KEYCTL_READ, id, buf, 0)
	if err != nil {
		return "", fmt.Errorf("reading from the session keyring: %w", err)
	}
	if n > len(buf) {
		return "", errors.New("the stored token is too long")
	}
	return string(buf[:n]), nil
}

func (s keyringStore) Save(token string) error {
	if _, err := unix.AddKey("user", s.description, []byte(token), unix.KEY_SPEC_SESSION_KEYRING); err != nil {
		return fmt.Errorf("adding to the session keyring: %w", err)
	}
	return nil
}
