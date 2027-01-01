package main

import (
	"errors"
	"strings"
	"testing"
)

// These tests use a stand-in for security(1) and never touch a Keychain.
func TestKeychainStore(t *testing.T) {
	var stored string
	var argv []string
	s := keychainStore{security: func(stdin string, args ...string) (string, error) {
		argv = append(argv, strings.Join(args, " "))
		if args[0] == "-i" {
			fields := strings.Fields(stdin)
			stored = fields[len(fields)-1]
			return "", nil
		}
		if stored == "" {
			return "", &securityError{code: securityNotFound}
		}
		return stored + "\n", nil
	}}

	if _, err := s.Load(); !errors.Is(err, errNoToken) {
		t.Fatalf("empty: %v", err)
	}
	if err := s.Save("secret_value"); err != nil {
		t.Fatal(err)
	}
	if got, err := s.Load(); err != nil || got != "secret_value" {
		t.Fatalf("Load = %q, %v", got, err)
	}
	if strings.Contains(strings.Join(argv, " "), "secret_value") {
		t.Errorf("token passed as an argument: %q", argv)
	}
}

func TestKeychainErrors(t *testing.T) {
	locked := keychainStore{security: func(string, ...string) (string, error) {
		return "", &securityError{code: 51}
	}}
	if _, err := locked.Load(); err == nil || errors.Is(err, errNoToken) {
		t.Errorf("Load = %v, want an error other than errNoToken", err)
	}
	silent := keychainStore{security: func(_ string, args ...string) (string, error) {
		if args[0] == "-i" {
			return "", nil
		}
		return "", &securityError{code: securityNotFound}
	}}
	if err := silent.Save("x"); err == nil {
		t.Error("Save that stored nothing: no error")
	}
}
