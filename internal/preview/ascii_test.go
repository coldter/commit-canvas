// internal/preview/ascii_test.go
package preview

import (
	"strings"
	"testing"
	"time"

	"github.com/coldter/commit-canvas/internal/grid"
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
	// Empty grid should have spaces (no activity)
	if len(out) == 0 {
		t.Error("expected non-empty output")
	}
}

func TestRenderIntensity_Levels(t *testing.T) {
	var g grid.IntensityGrid
	g[0][0] = 0
	g[0][1] = 1
	g[0][2] = 2
	g[0][3] = 3
	g[0][4] = 4
	start := time.Date(2025, 1, 5, 0, 0, 0, 0, time.UTC) // a Sunday
	out := RenderIntensity(g, start)
	if !strings.Contains(out, "░░") {
		t.Error("expected light shade for level 1")
	}
	if !strings.Contains(out, "▒▒") {
		t.Error("expected medium shade for level 2")
	}
	if !strings.Contains(out, "▓▓") {
		t.Error("expected dark shade for level 3")
	}
	if !strings.Contains(out, "██") {
		t.Error("expected full block for level 4")
	}
}

func TestRenderIntensity_HasMonthHeaders(t *testing.T) {
	var g grid.IntensityGrid
	start := time.Date(2025, 1, 5, 0, 0, 0, 0, time.UTC)
	out := RenderIntensity(g, start)
	if !strings.Contains(out, "Jan") {
		t.Error("expected Jan in month header")
	}
	if !strings.Contains(out, "Feb") {
		t.Error("expected Feb in month header")
	}
}

func TestRenderIntensity_HasDayLabels(t *testing.T) {
	var g grid.IntensityGrid
	start := time.Date(2025, 1, 5, 0, 0, 0, 0, time.UTC)
	out := RenderIntensity(g, start)
	if !strings.Contains(out, "Mon") {
		t.Error("expected Mon day label")
	}
	if !strings.Contains(out, "Wed") {
		t.Error("expected Wed day label")
	}
	if !strings.Contains(out, "Fri") {
		t.Error("expected Fri day label")
	}
}

func TestRenderIntensity_HasLegend(t *testing.T) {
	var g grid.IntensityGrid
	start := time.Date(2025, 1, 5, 0, 0, 0, 0, time.UTC)
	out := RenderIntensity(g, start)
	if !strings.Contains(out, "Less") {
		t.Error("expected 'Less' in legend")
	}
	if !strings.Contains(out, "More") {
		t.Error("expected 'More' in legend")
	}
}
