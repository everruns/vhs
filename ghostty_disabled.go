//go:build !ghostty || windows

package main

import "fmt"

func newGhosttyTerminal(Shell) (ghosttyTerminal, error) {
	return nil, fmt.Errorf("ghostty renderer is unavailable in this build: on macOS or Linux, rebuild VHS with -tags ghostty")
}
