// internal/font/font_test.go
package font

import "testing"

func TestGetGlyph_A(t *testing.T) {
	g, ok := GetGlyph('A')
	if !ok {
		t.Fatal("expected glyph for 'A' to exist")
	}
	if len(g) != 7 {
		t.Fatalf("expected 7 rows, got %d", len(g))
	}
	if len(g[0]) != 5 {
		t.Fatalf("expected 5 cols, got %d", len(g[0]))
	}
	// Row 0 of 'A': .XXX. => false,true,true,true,false
	expected := [5]bool{false, true, true, true, false}
	if g[0] != expected {
		t.Errorf("row 0: got %v, want %v", g[0], expected)
	}
}

func TestGetGlyph_Lowercase(t *testing.T) {
	g, ok := GetGlyph('a')
	if !ok {
		t.Fatal("expected lowercase 'a' to map to uppercase 'A'")
	}
	gUpper, _ := GetGlyph('A')
	if g != gUpper {
		t.Error("expected lowercase to return same glyph as uppercase")
	}
}

func TestGetGlyph_Space(t *testing.T) {
	g, ok := GetGlyph(' ')
	if !ok {
		t.Fatal("expected glyph for space to exist")
	}
	for r := 0; r < 7; r++ {
		for c := 0; c < 5; c++ {
			if g[r][c] {
				t.Errorf("space should be all false, got true at [%d][%d]", r, c)
			}
		}
	}
}

func TestGetGlyph_Unsupported(t *testing.T) {
	_, ok := GetGlyph('@')
	if ok {
		t.Error("expected '@' to be unsupported")
	}
}

func TestCharWidth(t *testing.T) {
	if CharWidth() != 5 {
		t.Errorf("expected char width 5, got %d", CharWidth())
	}
}

func TestCharHeight(t *testing.T) {
	if CharHeight() != 7 {
		t.Errorf("expected char height 7, got %d", CharHeight())
	}
}
