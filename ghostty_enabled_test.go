//go:build ghostty && !windows

package main

import (
	"bytes"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	libghostty "go.mitchellh.com/libghostty"
)

func TestCellGeometryRects(t *testing.T) {
	bounds := image.Rect(10, 20, 26, 36)
	tests := []struct {
		name string
		text string
		want []image.Rectangle
	}{
		{
			name: "upper half block",
			text: "▀",
			want: []image.Rectangle{image.Rect(10, 20, 26, 28)},
		},
		{
			name: "left eighth block",
			text: "▏",
			want: []image.Rectangle{image.Rect(10, 20, 12, 36)},
		},
		{
			name: "horizontal box line",
			text: "─",
			want: []image.Rectangle{image.Rect(10, 27, 26, 29)},
		},
		{
			name: "box corner",
			text: "┌",
			want: []image.Rectangle{
				image.Rect(17, 27, 26, 29),
				image.Rect(17, 27, 19, 36),
			},
		},
		{
			name: "ordinary glyph",
			text: "A",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, ok := cellGeometryRects(test.text, bounds, 2)
			if ok != (test.want != nil) {
				t.Fatalf("cellGeometryRects() ok = %t, want %t", ok, test.want != nil)
			}
			if !reflect.DeepEqual(got, test.want) {
				t.Fatalf("cellGeometryRects() = %#v, want %#v", got, test.want)
			}
		})
	}
}

func TestGhosttyPartialTheme(t *testing.T) {
	term, err := libghostty.NewTerminal(libghostty.WithSize(2, 1))
	requireNoErr(t, err)
	defer term.Close()

	backend := &ghosttyBackend{term: term}
	requireNoErr(t, backend.configureTheme(Theme{Background: "#123456"}))

	background, err := term.ColorBackground()
	requireNoErr(t, err)
	if background == nil || *background != (libghostty.ColorRGB{R: 0x12, G: 0x34, B: 0x56}) {
		t.Fatalf("background = %#v, want #123456", background)
	}
	foreground, err := term.ColorForeground()
	requireNoErr(t, err)
	if foreground == nil {
		t.Fatal("partial theme removed the default foreground")
	}
	palette, err := term.ColorPalette()
	requireNoErr(t, err)
	if palette == nil {
		t.Fatal("partial theme removed the default palette")
	}
}

func TestGhosttyRenderStateSnapshot(t *testing.T) {
	term, err := libghostty.NewTerminal(libghostty.WithSize(4, 1))
	requireNoErr(t, err)
	defer term.Close()
	state, err := libghostty.NewRenderState()
	requireNoErr(t, err)
	defer state.Close()

	backend := &ghosttyBackend{term: term, state: state}
	requireNoErr(t, backend.configureTheme(DefaultTheme))
	term.VTWrite([]byte("\x1b[31;1mA\x1b[38;2;1;2;3;48;2;4;5;6m▀\x1b[0m"))
	requireNoErr(t, state.Update(term))

	cells, cols, rows, err := backend.snapshotLocked()
	requireNoErr(t, err)
	if cols != 4 || rows != 1 {
		t.Fatalf("snapshot size = %dx%d, want 4x1", cols, rows)
	}
	if cells[0][0].text != "A" || !cells[0][0].bold {
		t.Fatalf("first cell = %#v, want bold A", cells[0][0])
	}
	wantRed, err := ghosttyRGB(DefaultTheme.Red)
	requireNoErr(t, err)
	if cells[0][0].foreground != rgba(wantRed) {
		t.Fatalf("first-cell foreground = %#v, want %#v", cells[0][0].foreground, rgba(wantRed))
	}
	if cells[0][1].text != "▀" {
		t.Fatalf("second-cell text = %q, want upper-half block", cells[0][1].text)
	}
	if cells[0][1].foreground != (color.RGBA{R: 1, G: 2, B: 3, A: 0xff}) {
		t.Fatalf("second-cell foreground = %#v, want #010203", cells[0][1].foreground)
	}
	if cells[0][1].background != (color.RGBA{R: 4, G: 5, B: 6, A: 0xff}) {
		t.Fatalf("second-cell background = %#v, want #040506", cells[0][1].background)
	}
}

func TestGhosttyGeometryGolden(t *testing.T) {
	const cellSize = 8
	glyphs := []rune("▀▏─┌╭")
	img := image.NewRGBA(image.Rect(0, 0, len(glyphs)*cellSize, cellSize))
	for i, glyph := range glyphs {
		rects, ok := cellGeometryRects(
			string(glyph),
			image.Rect(i*cellSize, 0, (i+1)*cellSize, cellSize),
			1,
		)
		if !ok {
			t.Fatalf("glyph %q is not rendered geometrically", glyph)
		}
		for _, rect := range rects {
			draw.Draw(img, rect, image.NewUniform(color.White), image.Point{}, draw.Src)
		}
	}

	var got strings.Builder
	for y := 0; y < img.Bounds().Dy(); y++ {
		for x := 0; x < img.Bounds().Dx(); x++ {
			if img.RGBAAt(x, y).A == 0 {
				got.WriteByte('.')
			} else {
				got.WriteByte('#')
			}
		}
		got.WriteByte('\n')
	}

	path := filepath.Join("testdata", "ghostty_geometry.golden")
	want, err := os.ReadFile(path)
	requireNoErr(t, err)
	if got.String() != string(want) {
		t.Fatalf("geometry raster differs from %s:\n%s", path, got.String())
	}
}

func TestGhosttyBackendEndToEnd(t *testing.T) {
	shell, err := exec.LookPath("sh")
	if err != nil {
		t.Skip("sh is unavailable")
	}
	terminal, err := newGhosttyTerminal(Shell{
		Command: []string{shell},
		Env:     []string{"PS1=> "},
	})
	requireNoErr(t, err)
	defer func() { requireNoErr(t, terminal.Close()) }()
	defer func() { requireNoErr(t, terminal.Terminate()) }()

	options := DefaultVHSOptions()
	options.Video.Style.Width = 320
	options.Video.Style.Height = 160
	options.Video.Style.Padding = 0
	requireNoErr(t, terminal.Setup(&options))
	requireNoErr(t, terminal.TypeText("printf 'GHOSTTY_E2E\\n'\n"))

	deadline := time.Now().Add(5 * time.Second)
	for {
		lines, bufferErr := terminal.Buffer()
		requireNoErr(t, bufferErr)
		if strings.Contains(strings.Join(lines, "\n"), "GHOSTTY_E2E") {
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("terminal output did not appear: %#v", lines)
		}
		time.Sleep(10 * time.Millisecond)
	}

	textPNG, cursorPNG, err := terminal.Capture()
	requireNoErr(t, err)
	for name, data := range map[string][]byte{"text": textPNG, "cursor": cursorPNG} {
		img, decodeErr := png.Decode(bytes.NewReader(data))
		requireNoErr(t, decodeErr)
		if img.Bounds().Dx() != 320 || img.Bounds().Dy() != 160 {
			t.Fatalf("%s frame size = %v, want 320x160", name, img.Bounds())
		}
	}
}
