package main

import (
	"testing"

	"github.com/charmbracelet/vhs/parser"
	"github.com/go-rod/rod/lib/input"
)

type recordedGhosttyKey struct {
	key       input.Key
	modifiers ghosttyModifiers
}

type recordingGhosttyTerminal struct {
	keys    []recordedGhosttyKey
	text    string
	scrolls []int
}

func (*recordingGhosttyTerminal) Setup(*Options) error             { return nil }
func (*recordingGhosttyTerminal) Close() error                     { return nil }
func (*recordingGhosttyTerminal) Terminate() error                 { return nil }
func (*recordingGhosttyTerminal) Buffer() ([]string, error)        { return []string{"buffer"}, nil }
func (*recordingGhosttyTerminal) CurrentLine() (string, error)     { return "line", nil }
func (*recordingGhosttyTerminal) Capture() ([]byte, []byte, error) { return nil, nil, nil }
func (t *recordingGhosttyTerminal) TypeText(text string) error     { t.text += text; return nil }
func (t *recordingGhosttyTerminal) Scroll(delta int) error {
	t.scrolls = append(t.scrolls, delta)
	return nil
}
func (t *recordingGhosttyTerminal) TypeKey(key input.Key, modifiers ghosttyModifiers) error {
	t.keys = append(t.keys, recordedGhosttyKey{key: key, modifiers: modifiers})
	return nil
}

func TestGhosttyCommandRouting(t *testing.T) {
	terminal := &recordingGhosttyTerminal{}
	v := New()
	v.Options.Renderer = RendererGhostty
	v.Options.TypingSpeed = 0
	v.ghostty = terminal

	requireNoErr(t, ExecuteType(parser.Command{Args: "tuika"}, &v))
	requireNoErr(t, ExecuteKey(input.Enter)(parser.Command{}, &v))
	requireNoErr(t, ExecuteCtrl(parser.Command{Args: "Shift Alt a"}, &v))
	requireNoErr(t, ExecuteAlt(parser.Command{Args: "xy"}, &v))
	requireNoErr(t, ExecuteShift(parser.Command{Args: "Tab"}, &v))
	requireNoErr(t, ExecuteScroll(-1)(parser.Command{Args: "2"}, &v))

	if terminal.text != "tuika" {
		t.Fatalf("typed text = %q, want %q", terminal.text, "tuika")
	}
	wantKeys := []recordedGhosttyKey{
		{key: input.Enter},
		{key: input.KeyA, modifiers: ghosttyModCtrl | ghosttyModShift | ghosttyModAlt},
		{key: input.KeyX, modifiers: ghosttyModAlt},
		{key: input.KeyY, modifiers: ghosttyModAlt},
		{key: input.Tab, modifiers: ghosttyModShift},
	}
	if len(terminal.keys) != len(wantKeys) {
		t.Fatalf("key count = %d, want %d: %#v", len(terminal.keys), len(wantKeys), terminal.keys)
	}
	for i, want := range wantKeys {
		if terminal.keys[i] != want {
			t.Errorf("key %d = %#v, want %#v", i, terminal.keys[i], want)
		}
	}
	if len(terminal.scrolls) != 2 || terminal.scrolls[0] != -1 || terminal.scrolls[1] != -1 {
		t.Fatalf("scrolls = %#v, want [-1 -1]", terminal.scrolls)
	}

	lines, err := v.Buffer()
	requireNoErr(t, err)
	if len(lines) != 1 || lines[0] != "buffer" {
		t.Fatalf("buffer = %#v, want [buffer]", lines)
	}
	line, err := v.CurrentLine()
	requireNoErr(t, err)
	if line != "line" {
		t.Fatalf("current line = %q, want %q", line, "line")
	}
}
