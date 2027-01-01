package main

import (
	"errors"
	"fmt"
	"os/exec"
	"strings"
)

const (
	keychainService = "github.com"
	keychainAccount = "token"
	// errSecItemNotFound as reported by security(1).
	securityNotFound = 44
)

// keychainStore keeps the token in the default Keychain through security(1).
type keychainStore struct {
	// security runs /usr/bin/security with stdin and returns its standard output.
	security func(stdin string, args ...string) (string, error)
}

type securityError struct {
	code   int
	stderr string
}

func (e *securityError) Error() string {
	return fmt.Sprintf("security exited %d: %s", e.code, e.stderr)
}

func runSecurity(stdin string, args ...string) (string, error) {
	cmd := exec.Command("/usr/bin/security", args...)
	cmd.Stdin = strings.NewReader(stdin)
	var stdout, stderr strings.Builder
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	err := cmd.Run()
	var exit *exec.ExitError
	if errors.As(err, &exit) {
		return "", &securityError{exit.ExitCode(), strings.TrimSpace(stderr.String())}
	}
	return stdout.String(), err
}

func newTokenStore() (tokenStore, error) {
	return keychainStore{security: runSecurity}, nil
}

func (s keychainStore) Load() (string, error) {
	out, err := s.security("", "find-generic-password", "-s", keychainService, "-a", keychainAccount, "-w")
	var se *securityError
	if errors.As(err, &se) && se.code == securityNotFound {
		return "", errNoToken
	}
	return strings.TrimRight(out, "\n"), err
}

// Save passes the token on standard input so that it never appears in the
// process list. The caller has checked it against tokenPattern.
func (s keychainStore) Save(token string) error {
	command := fmt.Sprintf("add-generic-password -U -s %s -a %s -w %s\n", keychainService, keychainAccount, token)
	if _, err := s.security(command, "-i"); err != nil {
		return err
	}
	// security -i can exit 0 when a command in it fails, so read the token back.
	stored, err := s.Load()
	if err != nil {
		return fmt.Errorf("the Keychain did not keep the token: %w", err)
	}
	if stored != token {
		return errors.New("the Keychain did not keep the new token")
	}
	return nil
}
