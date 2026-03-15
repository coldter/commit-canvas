// internal/grid/grid_test.go
package grid

import (
	"strings"
	"testing"
)

func TestRenderMessage_SingleChar(t *testing.T) {
	g, err := RenderMessage("I", RenderOptions{
		Align:   AlignLeft,
		Padding: 1,
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(g) != 7 {
		t.Fatalf("expected 7 rows, got %d", len(g))
	}
	if len(g[0]) != 53 {
		t.Fatalf("expected 53 cols, got %d", len(g[0]))
	}
	// 'I' row 0: all 5 columns true
	for c := 0; c < 5; c++ {
		if !g[0][c] {
			t.Errorf("expected g[0][%d] to be true for 'I'", c)
		}
	}
}

func TestRenderMessage_Alignment(t *testing.T) {
	// 'I' takes 5 cols. Center in 53 cols => offset = (53-5)/2 = 24
	g, err := RenderMessage("I", RenderOptions{
		Align:   AlignCenter,
		Padding: 1,
	})
	if err != nil {
		t.Fatal(err)
	}
	if !g[0][24] {
		t.Error("expected centered 'I' to start at col 24")
	}
	if g[0][23] {
		t.Error("expected col 23 to be empty for centered 'I'")
	}
}

func TestRenderMessage_TooLong_Truncate(t *testing.T) {
	long := strings.Repeat("A", 20)
	g, err := RenderMessage(long, RenderOptions{
		Align:    AlignLeft,
		Padding:  1,
		Overflow: OverflowTruncate,
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(g[0]) != 53 {
		t.Fatalf("expected 53 cols, got %d", len(g[0]))
	}
}

func TestRenderMessage_TooLong_Error(t *testing.T) {
	long := strings.Repeat("A", 20)
	_, err := RenderMessage(long, RenderOptions{
		Align:    AlignLeft,
		Padding:  1,
		Overflow: OverflowError,
	})
	if err == nil {
		t.Fatal("expected error for overflow with OverflowError mode")
	}
}

func TestRenderMessage_Empty(t *testing.T) {
	_, err := RenderMessage("", RenderOptions{})
	if err == nil {
		t.Fatal("expected error for empty message")
	}
}

func TestRenderMessage_UnsupportedChars(t *testing.T) {
	g, err := RenderMessage("A@B", RenderOptions{
		Align:   AlignLeft,
		Padding: 1,
	})
	if err != nil {
		t.Fatal(err)
	}
	// Should render as "AB" (11 cols: 5+1+5)
	if g[0][5] {
		t.Error("expected col 5 to be padding between A and B")
	}
	if !g[0][6] {
		t.Error("expected col 6 to be start of B glyph")
	}
}

func TestMaxCharsPerYear(t *testing.T) {
	max := MaxCharsPerYear(1)
	if max != 8 {
		t.Errorf("expected 8, got %d", max)
	}
}
