// internal/preview/ascii_test.go
package preview

import (
	"strings"
	"testing"

	"github.com/user/github-activity/internal/grid"
)

func TestRenderASCII_EmptyGrid(t *testing.T) {
	g := grid.Grid{}
	out := RenderASCII(g)
	if out == "" {
		t.Fatal("expected non-empty output even for empty grid")
	}
	lines := strings.Split(strings.TrimRight(out, "\n"), "\n")
	if len(lines) != 7 {
		t.Errorf("expected 7 lines, got %d", len(lines))
	}
}

func TestRenderASCII_HasActiveCell(t *testing.T) {
	var g grid.Grid
	g[0][0] = true
	out := RenderASCII(g)
	if !strings.Contains(out, "█") {
		t.Error("expected filled block character for active cell")
	}
}

func TestRenderASCII_InactiveCell(t *testing.T) {
	g := grid.Grid{}
	out := RenderASCII(g)
	if !strings.Contains(out, "░") {
		t.Error("expected light block character for inactive cell")
	}
}
