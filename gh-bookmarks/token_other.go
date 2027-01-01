//go:build !darwin && !linux

package main

import (
	"fmt"
	"runtime"
)

func newTokenStore() (tokenStore, error) {
	return nil, fmt.Errorf("unsupported platform %s: gh-bookmarks runs on macOS and Linux", runtime.GOOS)
}
