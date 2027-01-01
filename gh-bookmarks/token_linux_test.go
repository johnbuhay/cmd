package main

import (
	"errors"
	"fmt"
	"os"
	"testing"

	"golang.org/x/sys/unix"
)

// Uses the real session keyring, under a name of its own.
func TestKeyringStore(t *testing.T) {
	s := keyringStore{description: fmt.Sprintf("gh-bookmarks-test:%d", os.Getpid())}
	_, err := s.Load()
	if errors.Is(err, unix.EPERM) || errors.Is(err, unix.ENOSYS) {
		t.Skipf("keyctl is not available: %v", err)
	}
	if !errors.Is(err, errNoToken) {
		t.Fatalf("empty: %v", err)
	}
	if err := s.Save("one"); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if id, err := unix.KeyctlSearch(unix.KEY_SPEC_SESSION_KEYRING, "user", s.description, 0); err == nil {
			_, _ = unix.KeyctlInt(unix.KEYCTL_UNLINK, id, unix.KEY_SPEC_SESSION_KEYRING, 0, 0)
		}
	})
	if err := s.Save("two"); err != nil {
		t.Fatal(err)
	}
	if got, err := s.Load(); err != nil || got != "two" {
		t.Fatalf("Load = %q, %v", got, err)
	}
}
