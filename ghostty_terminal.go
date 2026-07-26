package main

import (
	"github.com/go-rod/rod/lib/input"
)

type ghosttyModifiers uint8

const (
	ghosttyModShift ghosttyModifiers = 1 << iota
	ghosttyModCtrl
	ghosttyModAlt
)

// ghosttyTerminal isolates the optional cgo-backed renderer from the default
// xterm build. Implementations are selected with the ghostty build tag.
type ghosttyTerminal interface {
	Setup(*Options) error
	Close() error
	Terminate() error
	TypeKey(input.Key, ghosttyModifiers) error
	TypeText(string) error
	Scroll(int) error
	Buffer() ([]string, error)
	CurrentLine() (string, error)
	Capture() (text, cursor []byte, err error)
}
