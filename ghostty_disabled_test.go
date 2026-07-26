//go:build !ghostty || windows

package main

import (
	"strings"
	"testing"
)

func TestGhosttyRendererRequiresBuildTag(t *testing.T) {
	_, err := newGhosttyTerminal(Shells[bash])
	if err == nil || !strings.Contains(err.Error(), "-tags ghostty") {
		t.Fatalf("expected build-tag guidance, got %v", err)
	}
}
