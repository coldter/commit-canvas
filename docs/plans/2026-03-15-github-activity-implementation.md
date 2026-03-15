# GitHub Activity Implementation Plan

> **For Claude:** REQUIRED SUB-SKILL: Use superpowers:executing-plans to implement this plan task-by-task.

**Goal:** Build a Go CLI tool that renders custom messages on GitHub's contribution graph by generating strategically backdated commits.

**Architecture:** Single Go binary shells out to `git` for commit operations. Internal packages handle font rendering, grid/date mapping, ASCII preview, GitHub contribution scraping, and git operations. Cobra for CLI, Bubble Tea for TUI.

**Tech Stack:** Go 1.24, Cobra, Bubble Tea, Lip Gloss, golangci-lint

---

### Task 1: Project Scaffolding

**Files:**
- Create: `go.mod`
- Create: `main.go`
- Create: `Makefile`

**Step 1: Initialize Go module**

Run: `go mod init github.com/user/github-activity`
Expected: `go.mod` created

**Step 2: Create main.go entry point**

```go
package main

import (
	"fmt"
	"os"

	"github.com/user/github-activity/cmd"
)

func main() {
	if err := cmd.Execute(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}
```

**Step 3: Create Makefile**

```makefile
.PHONY: build test lint clean

BINARY=github-activity

build:
	go build -o $(BINARY) .

test:
	go test ./... -v -race

lint:
	golangci-lint run ./...

clean:
	rm -f $(BINARY)
```

**Step 4: Install Cobra dependency and create cmd/root.go stub**

Run: `go get github.com/spf13/cobra`

```go
// cmd/root.go
package cmd

import (
	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "github-activity",
	Short: "Write messages on your GitHub contribution graph",
	Long:  "A CLI tool that generates backdated git commits to render custom messages as pixel art on GitHub's contribution graph.",
}

// Execute runs the root command.
func Execute() error {
	return rootCmd.Execute()
}
```

**Step 5: Verify it compiles**

Run: `go build -o github-activity .`
Expected: Binary created, no errors

**Step 6: Commit**

```bash
git add main.go go.mod go.sum cmd/root.go Makefile
git commit -m "feat: scaffold project with Go module, main entry point, and Cobra root command"
```

---

### Task 2: Font Package — Bitmap Data

**Files:**
- Create: `internal/font/font.go`
- Create: `internal/font/font_test.go`

**Step 1: Write the failing test**

```go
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
```

**Step 2: Run test to verify it fails**

Run: `go test ./internal/font/ -v`
Expected: FAIL — package doesn't exist yet

**Step 3: Implement font.go with full 5x7 bitmaps**

```go
// internal/font/font.go
package font

import "unicode"

// Glyph is a 7-row by 5-column bitmap for a character.
type Glyph [7][5]bool

const (
	charWidth  = 5
	charHeight = 7
)

// CharWidth returns the width of each character in columns.
func CharWidth() int { return charWidth }

// CharHeight returns the height of each character in rows.
func CharHeight() int { return charHeight }

// GetGlyph returns the bitmap for a character. Lowercase is auto-uppercased.
// Returns false if the character is unsupported.
func GetGlyph(ch rune) (Glyph, bool) {
	ch = unicode.ToUpper(ch)
	g, ok := glyphs[ch]
	return g, ok
}

// SupportedChars returns all supported characters.
func SupportedChars() []rune {
	chars := make([]rune, 0, len(glyphs))
	for ch := range glyphs {
		chars = append(chars, ch)
	}
	return chars
}

// p is shorthand for building rows: 1=true, 0=false
func r(a, b, c, d, e int) [5]bool {
	return [5]bool{a == 1, b == 1, c == 1, d == 1, e == 1}
}

var glyphs = map[rune]Glyph{
	' ': {r(0, 0, 0, 0, 0), r(0, 0, 0, 0, 0), r(0, 0, 0, 0, 0), r(0, 0, 0, 0, 0), r(0, 0, 0, 0, 0), r(0, 0, 0, 0, 0), r(0, 0, 0, 0, 0)},
	'A': {r(0, 1, 1, 1, 0), r(1, 0, 0, 0, 1), r(1, 0, 0, 0, 1), r(1, 1, 1, 1, 1), r(1, 0, 0, 0, 1), r(1, 0, 0, 0, 1), r(1, 0, 0, 0, 1)},
	'B': {r(1, 1, 1, 1, 0), r(1, 0, 0, 0, 1), r(1, 0, 0, 0, 1), r(1, 1, 1, 1, 0), r(1, 0, 0, 0, 1), r(1, 0, 0, 0, 1), r(1, 1, 1, 1, 0)},
	'C': {r(0, 1, 1, 1, 0), r(1, 0, 0, 0, 1), r(1, 0, 0, 0, 0), r(1, 0, 0, 0, 0), r(1, 0, 0, 0, 0), r(1, 0, 0, 0, 1), r(0, 1, 1, 1, 0)},
	'D': {r(1, 1, 1, 1, 0), r(1, 0, 0, 0, 1), r(1, 0, 0, 0, 1), r(1, 0, 0, 0, 1), r(1, 0, 0, 0, 1), r(1, 0, 0, 0, 1), r(1, 1, 1, 1, 0)},
	'E': {r(1, 1, 1, 1, 1), r(1, 0, 0, 0, 0), r(1, 0, 0, 0, 0), r(1, 1, 1, 1, 0), r(1, 0, 0, 0, 0), r(1, 0, 0, 0, 0), r(1, 1, 1, 1, 1)},
	'F': {r(1, 1, 1, 1, 1), r(1, 0, 0, 0, 0), r(1, 0, 0, 0, 0), r(1, 1, 1, 1, 0), r(1, 0, 0, 0, 0), r(1, 0, 0, 0, 0), r(1, 0, 0, 0, 0)},
	'G': {r(0, 1, 1, 1, 0), r(1, 0, 0, 0, 1), r(1, 0, 0, 0, 0), r(1, 0, 1, 1, 1), r(1, 0, 0, 0, 1), r(1, 0, 0, 0, 1), r(0, 1, 1, 1, 0)},
	'H': {r(1, 0, 0, 0, 1), r(1, 0, 0, 0, 1), r(1, 0, 0, 0, 1), r(1, 1, 1, 1, 1), r(1, 0, 0, 0, 1), r(1, 0, 0, 0, 1), r(1, 0, 0, 0, 1)},
	'I': {r(1, 1, 1, 1, 1), r(0, 0, 1, 0, 0), r(0, 0, 1, 0, 0), r(0, 0, 1, 0, 0), r(0, 0, 1, 0, 0), r(0, 0, 1, 0, 0), r(1, 1, 1, 1, 1)},
	'J': {r(0, 0, 1, 1, 1), r(0, 0, 0, 1, 0), r(0, 0, 0, 1, 0), r(0, 0, 0, 1, 0), r(0, 0, 0, 1, 0), r(1, 0, 0, 1, 0), r(0, 1, 1, 0, 0)},
	'K': {r(1, 0, 0, 0, 1), r(1, 0, 0, 1, 0), r(1, 0, 1, 0, 0), r(1, 1, 0, 0, 0), r(1, 0, 1, 0, 0), r(1, 0, 0, 1, 0), r(1, 0, 0, 0, 1)},
	'L': {r(1, 0, 0, 0, 0), r(1, 0, 0, 0, 0), r(1, 0, 0, 0, 0), r(1, 0, 0, 0, 0), r(1, 0, 0, 0, 0), r(1, 0, 0, 0, 0), r(1, 1, 1, 1, 1)},
	'M': {r(1, 0, 0, 0, 1), r(1, 1, 0, 1, 1), r(1, 0, 1, 0, 1), r(1, 0, 1, 0, 1), r(1, 0, 0, 0, 1), r(1, 0, 0, 0, 1), r(1, 0, 0, 0, 1)},
	'N': {r(1, 0, 0, 0, 1), r(1, 1, 0, 0, 1), r(1, 0, 1, 0, 1), r(1, 0, 0, 1, 1), r(1, 0, 0, 0, 1), r(1, 0, 0, 0, 1), r(1, 0, 0, 0, 1)},
	'O': {r(0, 1, 1, 1, 0), r(1, 0, 0, 0, 1), r(1, 0, 0, 0, 1), r(1, 0, 0, 0, 1), r(1, 0, 0, 0, 1), r(1, 0, 0, 0, 1), r(0, 1, 1, 1, 0)},
	'P': {r(1, 1, 1, 1, 0), r(1, 0, 0, 0, 1), r(1, 0, 0, 0, 1), r(1, 1, 1, 1, 0), r(1, 0, 0, 0, 0), r(1, 0, 0, 0, 0), r(1, 0, 0, 0, 0)},
	'Q': {r(0, 1, 1, 1, 0), r(1, 0, 0, 0, 1), r(1, 0, 0, 0, 1), r(1, 0, 0, 0, 1), r(1, 0, 1, 0, 1), r(1, 0, 0, 1, 0), r(0, 1, 1, 0, 1)},
	'R': {r(1, 1, 1, 1, 0), r(1, 0, 0, 0, 1), r(1, 0, 0, 0, 1), r(1, 1, 1, 1, 0), r(1, 0, 1, 0, 0), r(1, 0, 0, 1, 0), r(1, 0, 0, 0, 1)},
	'S': {r(0, 1, 1, 1, 0), r(1, 0, 0, 0, 1), r(1, 0, 0, 0, 0), r(0, 1, 1, 1, 0), r(0, 0, 0, 0, 1), r(1, 0, 0, 0, 1), r(0, 1, 1, 1, 0)},
	'T': {r(1, 1, 1, 1, 1), r(0, 0, 1, 0, 0), r(0, 0, 1, 0, 0), r(0, 0, 1, 0, 0), r(0, 0, 1, 0, 0), r(0, 0, 1, 0, 0), r(0, 0, 1, 0, 0)},
	'U': {r(1, 0, 0, 0, 1), r(1, 0, 0, 0, 1), r(1, 0, 0, 0, 1), r(1, 0, 0, 0, 1), r(1, 0, 0, 0, 1), r(1, 0, 0, 0, 1), r(0, 1, 1, 1, 0)},
	'V': {r(1, 0, 0, 0, 1), r(1, 0, 0, 0, 1), r(1, 0, 0, 0, 1), r(1, 0, 0, 0, 1), r(0, 1, 0, 1, 0), r(0, 1, 0, 1, 0), r(0, 0, 1, 0, 0)},
	'W': {r(1, 0, 0, 0, 1), r(1, 0, 0, 0, 1), r(1, 0, 0, 0, 1), r(1, 0, 1, 0, 1), r(1, 0, 1, 0, 1), r(1, 1, 0, 1, 1), r(1, 0, 0, 0, 1)},
	'X': {r(1, 0, 0, 0, 1), r(1, 0, 0, 0, 1), r(0, 1, 0, 1, 0), r(0, 0, 1, 0, 0), r(0, 1, 0, 1, 0), r(1, 0, 0, 0, 1), r(1, 0, 0, 0, 1)},
	'Y': {r(1, 0, 0, 0, 1), r(1, 0, 0, 0, 1), r(0, 1, 0, 1, 0), r(0, 0, 1, 0, 0), r(0, 0, 1, 0, 0), r(0, 0, 1, 0, 0), r(0, 0, 1, 0, 0)},
	'Z': {r(1, 1, 1, 1, 1), r(0, 0, 0, 0, 1), r(0, 0, 0, 1, 0), r(0, 0, 1, 0, 0), r(0, 1, 0, 0, 0), r(1, 0, 0, 0, 0), r(1, 1, 1, 1, 1)},
	'0': {r(0, 1, 1, 1, 0), r(1, 0, 0, 0, 1), r(1, 0, 0, 1, 1), r(1, 0, 1, 0, 1), r(1, 1, 0, 0, 1), r(1, 0, 0, 0, 1), r(0, 1, 1, 1, 0)},
	'1': {r(0, 0, 1, 0, 0), r(0, 1, 1, 0, 0), r(0, 0, 1, 0, 0), r(0, 0, 1, 0, 0), r(0, 0, 1, 0, 0), r(0, 0, 1, 0, 0), r(0, 1, 1, 1, 0)},
	'2': {r(0, 1, 1, 1, 0), r(1, 0, 0, 0, 1), r(0, 0, 0, 0, 1), r(0, 0, 1, 1, 0), r(0, 1, 0, 0, 0), r(1, 0, 0, 0, 0), r(1, 1, 1, 1, 1)},
	'3': {r(0, 1, 1, 1, 0), r(1, 0, 0, 0, 1), r(0, 0, 0, 0, 1), r(0, 0, 1, 1, 0), r(0, 0, 0, 0, 1), r(1, 0, 0, 0, 1), r(0, 1, 1, 1, 0)},
	'4': {r(0, 0, 0, 1, 0), r(0, 0, 1, 1, 0), r(0, 1, 0, 1, 0), r(1, 0, 0, 1, 0), r(1, 1, 1, 1, 1), r(0, 0, 0, 1, 0), r(0, 0, 0, 1, 0)},
	'5': {r(1, 1, 1, 1, 1), r(1, 0, 0, 0, 0), r(1, 1, 1, 1, 0), r(0, 0, 0, 0, 1), r(0, 0, 0, 0, 1), r(1, 0, 0, 0, 1), r(0, 1, 1, 1, 0)},
	'6': {r(0, 1, 1, 1, 0), r(1, 0, 0, 0, 0), r(1, 0, 0, 0, 0), r(1, 1, 1, 1, 0), r(1, 0, 0, 0, 1), r(1, 0, 0, 0, 1), r(0, 1, 1, 1, 0)},
	'7': {r(1, 1, 1, 1, 1), r(0, 0, 0, 0, 1), r(0, 0, 0, 1, 0), r(0, 0, 1, 0, 0), r(0, 0, 1, 0, 0), r(0, 0, 1, 0, 0), r(0, 0, 1, 0, 0)},
	'8': {r(0, 1, 1, 1, 0), r(1, 0, 0, 0, 1), r(1, 0, 0, 0, 1), r(0, 1, 1, 1, 0), r(1, 0, 0, 0, 1), r(1, 0, 0, 0, 1), r(0, 1, 1, 1, 0)},
	'9': {r(0, 1, 1, 1, 0), r(1, 0, 0, 0, 1), r(1, 0, 0, 0, 1), r(0, 1, 1, 1, 1), r(0, 0, 0, 0, 1), r(0, 0, 0, 0, 1), r(0, 1, 1, 1, 0)},
	'-': {r(0, 0, 0, 0, 0), r(0, 0, 0, 0, 0), r(0, 0, 0, 0, 0), r(1, 1, 1, 1, 1), r(0, 0, 0, 0, 0), r(0, 0, 0, 0, 0), r(0, 0, 0, 0, 0)},
	'!': {r(0, 0, 1, 0, 0), r(0, 0, 1, 0, 0), r(0, 0, 1, 0, 0), r(0, 0, 1, 0, 0), r(0, 0, 1, 0, 0), r(0, 0, 0, 0, 0), r(0, 0, 1, 0, 0)},
	'.': {r(0, 0, 0, 0, 0), r(0, 0, 0, 0, 0), r(0, 0, 0, 0, 0), r(0, 0, 0, 0, 0), r(0, 0, 0, 0, 0), r(0, 0, 0, 0, 0), r(0, 0, 1, 0, 0)},
}
```

**Step 4: Run tests to verify they pass**

Run: `go test ./internal/font/ -v`
Expected: All PASS

**Step 5: Commit**

```bash
git add internal/font/
git commit -m "feat: add 5x7 pixel font package with A-Z, 0-9, and punctuation bitmaps"
```

---

### Task 3: Grid Package — Calendar Date Mapping

**Files:**
- Create: `internal/grid/calendar.go`
- Create: `internal/grid/calendar_test.go`

**Step 1: Write the failing tests**

```go
// internal/grid/calendar_test.go
package grid

import (
	"testing"
	"time"
)

func TestYearStartDate(t *testing.T) {
	tests := []struct {
		year     int
		wantDate time.Time // first Sunday on or before Jan 1
	}{
		{2025, time.Date(2024, 12, 29, 0, 0, 0, 0, time.UTC)}, // Jan 1 2025 = Wednesday
		{2023, time.Date(2023, 1, 1, 0, 0, 0, 0, time.UTC)},   // Jan 1 2023 = Sunday
		{2024, time.Date(2023, 12, 31, 0, 0, 0, 0, time.UTC)},  // Jan 1 2024 = Monday
	}
	for _, tt := range tests {
		t.Run(string(rune('0'+tt.year%10)), func(t *testing.T) {
			got := YearStartDate(tt.year)
			if !got.Equal(tt.wantDate) {
				t.Errorf("YearStartDate(%d) = %v, want %v", tt.year, got, tt.wantDate)
			}
		})
	}
}

func TestCellToDate(t *testing.T) {
	// 2025: graph starts Sun Dec 29 2024
	start := YearStartDate(2025)
	tests := []struct {
		col, row int
		wantDate time.Time
	}{
		{0, 0, start},                                              // first cell = start Sunday
		{0, 6, start.AddDate(0, 0, 6)},                             // first Saturday
		{1, 0, start.AddDate(0, 0, 7)},                             // second Sunday
		{52, 6, start.AddDate(0, 0, 52*7+6)},                       // last cell
	}
	for _, tt := range tests {
		got := CellToDate(start, tt.col, tt.row)
		if !got.Equal(tt.wantDate) {
			t.Errorf("CellToDate(start, %d, %d) = %v, want %v", tt.col, tt.row, got, tt.wantDate)
		}
	}
}

func TestDateInYear(t *testing.T) {
	start := YearStartDate(2025)
	// Cell (0,0) is Dec 29 2024 — not in year 2025
	if DateInYear(CellToDate(start, 0, 0), 2025) {
		t.Error("Dec 29 2024 should not be in year 2025")
	}
	// Cell (0,3) is Jan 1 2025 — in year 2025
	if !DateInYear(CellToDate(start, 0, 3), 2025) {
		t.Error("Jan 1 2025 should be in year 2025")
	}
}

func TestGridColumns(t *testing.T) {
	if GridColumns() != 53 {
		t.Errorf("expected 53 columns, got %d", GridColumns())
	}
}

func TestGridRows(t *testing.T) {
	if GridRows() != 7 {
		t.Errorf("expected 7 rows, got %d", GridRows())
	}
}
```

**Step 2: Run test to verify it fails**

Run: `go test ./internal/grid/ -v`
Expected: FAIL — package doesn't exist yet

**Step 3: Implement calendar.go**

```go
// internal/grid/calendar.go
package grid

import "time"

const (
	gridColumns = 53
	gridRows    = 7
)

// GridColumns returns the number of columns (weeks) in the contribution graph.
func GridColumns() int { return gridColumns }

// GridRows returns the number of rows (days per week) in the contribution graph.
func GridRows() int { return gridRows }

// YearStartDate returns the Sunday on or before January 1 of the given year.
// This is the first day shown on GitHub's contribution graph for that year.
func YearStartDate(year int) time.Time {
	jan1 := time.Date(year, 1, 1, 0, 0, 0, 0, time.UTC)
	offset := int(jan1.Weekday()) // Sunday=0
	return jan1.AddDate(0, 0, -offset)
}

// CellToDate converts a grid cell (col=week, row=day) to a calendar date.
func CellToDate(yearStart time.Time, col, row int) time.Time {
	return yearStart.AddDate(0, 0, col*7+row)
}

// DateInYear checks whether a date falls within the given calendar year.
func DateInYear(d time.Time, year int) bool {
	return d.Year() == year
}
```

**Step 4: Run tests to verify they pass**

Run: `go test ./internal/grid/ -v`
Expected: All PASS

**Step 5: Commit**

```bash
git add internal/grid/
git commit -m "feat: add calendar date mapping for contribution graph grid"
```

---

### Task 4: Grid Package — Message Rendering

**Files:**
- Modify: `internal/grid/grid.go` (create)
- Modify: `internal/grid/calendar_test.go` → `internal/grid/grid_test.go` (create new test file)

**Step 1: Write the failing tests**

```go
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
	// First col with content should be 24
	if !g[0][24] {
		t.Error("expected centered 'I' to start at col 24")
	}
	if g[0][23] {
		t.Error("expected col 23 to be empty for centered 'I'")
	}
}

func TestRenderMessage_TooLong_Truncate(t *testing.T) {
	long := strings.Repeat("A", 20) // 20 chars * 6 cols = 120, way over 53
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
	// '@' is unsupported, should be skipped
	g, err := RenderMessage("A@B", RenderOptions{
		Align:   AlignLeft,
		Padding: 1,
	})
	if err != nil {
		t.Fatal(err)
	}
	// Should render as "AB" (11 cols: 5+1+5)
	// Col 5 should be padding (false)
	if g[0][5] {
		t.Error("expected col 5 to be padding between A and B")
	}
	// Col 6 should be start of B
	if !g[0][6] {
		t.Error("expected col 6 to be start of B glyph")
	}
}

func TestMaxCharsPerYear(t *testing.T) {
	max := MaxCharsPerYear(1) // padding=1 => 6 cols per char
	if max != 8 {             // 53/6 = 8
		t.Errorf("expected 8, got %d", max)
	}
}
```

**Step 2: Run test to verify it fails**

Run: `go test ./internal/grid/ -v`
Expected: FAIL — functions don't exist

**Step 3: Implement grid.go**

```go
// internal/grid/grid.go
package grid

import (
	"fmt"
	"strings"
	"unicode"

	"github.com/user/github-activity/internal/font"
)

// Alignment controls where the message is placed in the grid.
type Alignment int

const (
	AlignLeft Alignment = iota
	AlignCenter
	AlignRight
)

// Overflow controls behavior when a message is too long.
type Overflow int

const (
	OverflowTruncate Overflow = iota
	OverflowError
	OverflowMultiYear
)

// RenderOptions configures message rendering.
type RenderOptions struct {
	Align     Alignment
	Padding   int
	Overflow  Overflow
	StartWeek int // 0 = auto
}

// Grid is a 7-row by 53-column bitmap representing the contribution graph.
type Grid [7][53]bool

// MaxCharsPerYear returns the max characters that fit in one year's graph.
func MaxCharsPerYear(padding int) int {
	charCols := font.CharWidth() + padding
	return gridColumns / charCols
}

// RenderMessage renders a text message into a contribution graph grid.
func RenderMessage(message string, opts RenderOptions) (Grid, error) {
	if strings.TrimSpace(message) == "" {
		return Grid{}, fmt.Errorf("message cannot be empty")
	}

	message = strings.ToUpper(message)

	// Filter to supported characters only
	var supported []rune
	for _, ch := range message {
		if _, ok := font.GetGlyph(ch); ok {
			supported = append(supported, ch)
		}
	}
	if len(supported) == 0 {
		return Grid{}, fmt.Errorf("no supported characters in message")
	}

	charCols := font.CharWidth() + opts.Padding
	totalCols := len(supported)*charCols - opts.Padding // no trailing padding

	if totalCols > gridColumns {
		switch opts.Overflow {
		case OverflowError:
			return Grid{}, fmt.Errorf("message requires %d columns but grid has %d (max %d chars with padding %d)",
				totalCols, gridColumns, MaxCharsPerYear(opts.Padding), opts.Padding)
		case OverflowTruncate:
			maxChars := MaxCharsPerYear(opts.Padding)
			supported = supported[:maxChars]
			totalCols = maxChars*charCols - opts.Padding
		case OverflowMultiYear:
			// For now, truncate to one year — multi-year is a future extension
			maxChars := MaxCharsPerYear(opts.Padding)
			supported = supported[:maxChars]
			totalCols = maxChars*charCols - opts.Padding
		}
	}

	// Calculate offset based on alignment
	offset := 0
	switch opts.Align {
	case AlignCenter:
		offset = (gridColumns - totalCols) / 2
	case AlignRight:
		offset = gridColumns - totalCols
	case AlignLeft:
		offset = 0
	}
	if opts.StartWeek > 0 {
		offset = opts.StartWeek
	}

	// Render characters into the grid
	var grid Grid
	col := offset
	for i, ch := range supported {
		glyph, _ := font.GetGlyph(ch)
		for row := 0; row < font.CharHeight(); row++ {
			for c := 0; c < font.CharWidth(); c++ {
				gc := col + c
				if gc >= 0 && gc < gridColumns {
					grid[row][gc] = glyph[row][c]
				}
			}
		}
		col += font.CharWidth()
		if i < len(supported)-1 {
			col += opts.Padding // add spacing between chars, not after last
		}
	}

	return grid, nil
}

// ParseAlignment converts a string to Alignment.
func ParseAlignment(s string) (Alignment, error) {
	switch strings.ToLower(s) {
	case "left":
		return AlignLeft, nil
	case "center":
		return AlignCenter, nil
	case "right":
		return AlignRight, nil
	default:
		return AlignLeft, fmt.Errorf("unknown alignment: %q (use left, center, right)", s)
	}
}

// ParseOverflow converts a string to Overflow.
func ParseOverflow(s string) (Overflow, error) {
	switch strings.ToLower(s) {
	case "truncate":
		return OverflowTruncate, nil
	case "error":
		return OverflowError, nil
	case "multi-year":
		return OverflowMultiYear, nil
	default:
		return OverflowTruncate, fmt.Errorf("unknown overflow mode: %q (use truncate, error, multi-year)", s)
	}
}

// ActiveCells returns all (col, row) pairs that are active in the grid.
func (g *Grid) ActiveCells() [][2]int {
	var cells [][2]int
	for row := 0; row < gridRows; row++ {
		for col := 0; col < gridColumns; col++ {
			if g[row][col] {
				cells = append(cells, [2]int{col, row})
			}
		}
	}
	return cells
}

// IsUpperOrSupported checks if a rune is renderable.
func IsUpperOrSupported(ch rune) bool {
	ch = unicode.ToUpper(ch)
	_, ok := font.GetGlyph(ch)
	return ok
}
```

**Step 4: Run tests to verify they pass**

Run: `go test ./internal/grid/ -v`
Expected: All PASS

**Step 5: Commit**

```bash
git add internal/grid/grid.go internal/grid/grid_test.go
git commit -m "feat: add message-to-grid rendering with alignment, overflow, and padding"
```

---

### Task 5: Preview Package — ASCII Rendering

**Files:**
- Create: `internal/preview/ascii.go`
- Create: `internal/preview/ascii_test.go`

**Step 1: Write the failing test**

```go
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
	// Should have 7 lines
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
```

**Step 2: Run test to verify it fails**

Run: `go test ./internal/preview/ -v`
Expected: FAIL

**Step 3: Implement ascii.go**

```go
// internal/preview/ascii.go
package preview

import (
	"fmt"
	"strings"

	"github.com/user/github-activity/internal/grid"
)

const (
	activeChar   = "█"
	inactiveChar = "░"
)

// RenderASCII renders a grid as an ASCII art string for terminal display.
func RenderASCII(g grid.Grid) string {
	var sb strings.Builder
	for row := 0; row < grid.GridRows(); row++ {
		for col := 0; col < grid.GridColumns(); col++ {
			if g[row][col] {
				sb.WriteString(activeChar)
			} else {
				sb.WriteString(inactiveChar)
			}
		}
		sb.WriteString("\n")
	}
	return sb.String()
}

// RenderASCIIWithHeader renders the grid with a header showing the message.
func RenderASCIIWithHeader(g grid.Grid, message string, year int) string {
	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("\n  Preview: %q on %d contribution graph\n\n", message, year))
	sb.WriteString(RenderASCII(g))
	sb.WriteString("\n")
	return sb.String()
}
```

**Step 4: Run tests to verify they pass**

Run: `go test ./internal/preview/ -v`
Expected: All PASS

**Step 5: Commit**

```bash
git add internal/preview/
git commit -m "feat: add ASCII preview rendering for contribution graph grid"
```

---

### Task 6: Git Package — Core Operations

**Files:**
- Create: `internal/git/git.go`
- Create: `internal/git/state.go`
- Create: `internal/git/git_test.go`

**Step 1: Write the failing tests**

```go
// internal/git/git_test.go
package git

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestInitRepo(t *testing.T) {
	dir := t.TempDir()
	repoPath := filepath.Join(dir, "test-repo")
	err := InitRepo(repoPath)
	if err != nil {
		t.Fatalf("InitRepo: %v", err)
	}
	// .git directory should exist
	info, err := os.Stat(filepath.Join(repoPath, ".git"))
	if err != nil {
		t.Fatalf("expected .git dir: %v", err)
	}
	if !info.IsDir() {
		t.Fatal("expected .git to be a directory")
	}
}

func TestCreateBackdatedCommit(t *testing.T) {
	dir := t.TempDir()
	repoPath := filepath.Join(dir, "test-repo")
	if err := InitRepo(repoPath); err != nil {
		t.Fatal(err)
	}
	date := time.Date(2025, 6, 15, 12, 0, 0, 0, time.UTC)
	err := CreateBackdatedCommit(repoPath, date, "Test User", "test@example.com", "commit msg")
	if err != nil {
		t.Fatalf("CreateBackdatedCommit: %v", err)
	}
}

func TestSaveAndLoadState(t *testing.T) {
	dir := t.TempDir()
	state := State{
		Message:       "HELLO",
		Year:          2025,
		CommitsPerDay: 10,
		Align:         "center",
		Version:       "1.0.0",
	}
	err := SaveState(dir, state)
	if err != nil {
		t.Fatalf("SaveState: %v", err)
	}
	loaded, err := LoadState(dir)
	if err != nil {
		t.Fatalf("LoadState: %v", err)
	}
	if loaded.Message != state.Message {
		t.Errorf("message: got %q, want %q", loaded.Message, state.Message)
	}
	if loaded.Year != state.Year {
		t.Errorf("year: got %d, want %d", loaded.Year, state.Year)
	}
}

func TestHasState(t *testing.T) {
	dir := t.TempDir()
	if HasState(dir) {
		t.Error("expected no state in empty dir")
	}
	state := State{Message: "X", Year: 2025, Version: "1.0.0"}
	if err := SaveState(dir, state); err != nil {
		t.Fatal(err)
	}
	if !HasState(dir) {
		t.Error("expected state to exist after saving")
	}
}
```

**Step 2: Run test to verify it fails**

Run: `go test ./internal/git/ -v`
Expected: FAIL

**Step 3: Implement state.go**

```go
// internal/git/state.go
package git

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"
)

const stateFileName = ".github-activity.json"

// State tracks the generated repo's configuration.
type State struct {
	Message       string    `json:"message"`
	Year          int       `json:"year"`
	CommitsPerDay int       `json:"commits_per_day"`
	Align         string    `json:"align"`
	CreatedAt     time.Time `json:"created_at"`
	Version       string    `json:"version"`
}

// SaveState writes the state file to the given directory.
func SaveState(dir string, state State) error {
	if state.CreatedAt.IsZero() {
		state.CreatedAt = time.Now().UTC()
	}
	data, err := json.MarshalIndent(state, "", "  ")
	if err != nil {
		return fmt.Errorf("marshaling state: %w", err)
	}
	path := filepath.Join(dir, stateFileName)
	return os.WriteFile(path, data, 0644)
}

// LoadState reads the state file from the given directory.
func LoadState(dir string) (State, error) {
	path := filepath.Join(dir, stateFileName)
	data, err := os.ReadFile(path)
	if err != nil {
		return State{}, fmt.Errorf("reading state file: %w", err)
	}
	var state State
	if err := json.Unmarshal(data, &state); err != nil {
		return State{}, fmt.Errorf("parsing state file: %w", err)
	}
	return state, nil
}

// HasState checks whether a state file exists in the given directory.
func HasState(dir string) bool {
	path := filepath.Join(dir, stateFileName)
	_, err := os.Stat(path)
	return err == nil
}
```

**Step 4: Implement git.go**

```go
// internal/git/git.go
package git

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"time"
)

// InitRepo creates a new git repository at the given path.
func InitRepo(repoPath string) error {
	if err := os.MkdirAll(repoPath, 0755); err != nil {
		return fmt.Errorf("creating repo directory: %w", err)
	}
	return runGit(repoPath, "init")
}

// CreateBackdatedCommit creates a commit with a specific date in the repo.
func CreateBackdatedCommit(repoPath string, date time.Time, name, email, message string) error {
	// Append to activity file
	activityFile := filepath.Join(repoPath, "activity.txt")
	f, err := os.OpenFile(activityFile, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		return fmt.Errorf("opening activity file: %w", err)
	}
	_, err = fmt.Fprintf(f, "%s\n", date.Format(time.RFC3339))
	f.Close()
	if err != nil {
		return fmt.Errorf("writing to activity file: %w", err)
	}

	// Stage the file
	if err := runGit(repoPath, "add", "activity.txt"); err != nil {
		return fmt.Errorf("staging activity file: %w", err)
	}

	// Commit with backdated timestamps
	dateStr := date.Format("2006-01-02T15:04:05")
	cmd := exec.Command("git", "commit", "-m", message,
		"--allow-empty-message")
	cmd.Dir = repoPath
	cmd.Env = append(os.Environ(),
		fmt.Sprintf("GIT_AUTHOR_DATE=%s", dateStr),
		fmt.Sprintf("GIT_COMMITTER_DATE=%s", dateStr),
		fmt.Sprintf("GIT_AUTHOR_NAME=%s", name),
		fmt.Sprintf("GIT_AUTHOR_EMAIL=%s", email),
		fmt.Sprintf("GIT_COMMITTER_NAME=%s", name),
		fmt.Sprintf("GIT_COMMITTER_EMAIL=%s", email),
	)
	if out, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("git commit: %w\n%s", err, string(out))
	}
	return nil
}

// AddRemote adds a remote origin to the repo.
func AddRemote(repoPath, remoteURL string) error {
	return runGit(repoPath, "remote", "add", "origin", remoteURL)
}

// Push pushes the repo to the remote.
func Push(repoPath string, force bool) error {
	args := []string{"push", "-u", "origin", "main"}
	if force {
		args = []string{"push", "-u", "origin", "main", "--force"}
	}
	return runGit(repoPath, args...)
}

// RenameBranch renames the current branch to the given name.
func RenameBranch(repoPath, name string) error {
	return runGit(repoPath, "branch", "-M", name)
}

func runGit(repoPath string, args ...string) error {
	cmd := exec.Command("git", args...)
	cmd.Dir = repoPath
	if out, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("git %v: %w\n%s", args, err, string(out))
	}
	return nil
}
```

**Step 5: Run tests to verify they pass**

Run: `go test ./internal/git/ -v`
Expected: All PASS

**Step 6: Commit**

```bash
git add internal/git/
git commit -m "feat: add git operations package with backdated commits and state tracking"
```

---

### Task 7: GitHub Package — Contribution Fetching & Calibration

**Files:**
- Create: `internal/github/contributions.go`
- Create: `internal/github/calibrate.go`
- Create: `internal/github/contributions_test.go`

**Step 1: Write the failing tests**

```go
// internal/github/contributions_test.go
package github

import (
	"testing"
)

func TestParseContributionSVG(t *testing.T) {
	// Minimal SVG snippet mimicking GitHub's contribution graph
	svg := `<svg>
<rect class="ContributionCalendar-day" data-date="2025-01-05" data-level="0" data-count="0"/>
<rect class="ContributionCalendar-day" data-date="2025-01-06" data-level="2" data-count="5"/>
<rect class="ContributionCalendar-day" data-date="2025-01-07" data-level="4" data-count="12"/>
</svg>`

	contributions, err := ParseContributionData([]byte(svg))
	if err != nil {
		t.Fatalf("ParseContributionData: %v", err)
	}
	if len(contributions) != 3 {
		t.Fatalf("expected 3 entries, got %d", len(contributions))
	}
	if contributions["2025-01-06"] != 5 {
		t.Errorf("expected count 5 for 2025-01-06, got %d", contributions["2025-01-06"])
	}
	if contributions["2025-01-07"] != 12 {
		t.Errorf("expected count 12 for 2025-01-07, got %d", contributions["2025-01-07"])
	}
}

func TestCalibrateCommitsPerDay(t *testing.T) {
	contributions := map[string]int{
		"2025-01-05": 0,
		"2025-01-06": 5,
		"2025-01-07": 12,
	}
	tests := []struct {
		contrast string
		wantMin  int
	}{
		{"high", 13},   // max(12) + 1 at minimum
		{"medium", 10}, // ~80% of max
		{"low", 5},     // ~40% of max
	}
	for _, tt := range tests {
		got := CalibrateCommitsPerDay(contributions, tt.contrast)
		if got < tt.wantMin {
			t.Errorf("contrast=%s: got %d, want >= %d", tt.contrast, got, tt.wantMin)
		}
	}
}

func TestCalibrateCommitsPerDay_Empty(t *testing.T) {
	got := CalibrateCommitsPerDay(nil, "high")
	if got < 1 {
		t.Errorf("expected at least 1 commit for empty contributions, got %d", got)
	}
}
```

**Step 2: Run test to verify it fails**

Run: `go test ./internal/github/ -v`
Expected: FAIL

**Step 3: Implement contributions.go**

```go
// internal/github/contributions.go
package github

import (
	"fmt"
	"io"
	"net/http"
	"regexp"
	"strconv"
	"time"
)

// FetchContributions fetches the contribution graph HTML for a GitHub user and year.
func FetchContributions(username string, year int) ([]byte, error) {
	url := fmt.Sprintf("https://github.com/users/%s/contributions?from=%d-12-01&to=%d-12-31", username, year, year)

	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Get(url)
	if err != nil {
		return nil, fmt.Errorf("fetching contributions: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("GitHub returned status %d (profile may be private)", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("reading response: %w", err)
	}
	return body, nil
}

var contributionRe = regexp.MustCompile(
	`data-date="(\d{4}-\d{2}-\d{2})"[^>]*data-count="(\d+)"`,
)

// ParseContributionData extracts date->count pairs from GitHub's contribution HTML/SVG.
func ParseContributionData(data []byte) (map[string]int, error) {
	matches := contributionRe.FindAllSubmatch(data, -1)
	contributions := make(map[string]int, len(matches))
	for _, m := range matches {
		date := string(m[1])
		count, err := strconv.Atoi(string(m[2]))
		if err != nil {
			continue
		}
		contributions[date] = count
	}
	return contributions, nil
}
```

**Step 4: Implement calibrate.go**

```go
// internal/github/calibrate.go
package github

// CalibrateCommitsPerDay calculates how many commits per active day
// are needed to ensure message pixels show as the darkest shade.
func CalibrateCommitsPerDay(contributions map[string]int, contrast string) int {
	maxCount := 0
	for _, count := range contributions {
		if count > maxCount {
			maxCount = count
		}
	}

	if maxCount == 0 {
		// No existing activity — minimal commits suffice
		switch contrast {
		case "high":
			return 10
		case "medium":
			return 5
		default:
			return 3
		}
	}

	switch contrast {
	case "high":
		return maxCount + maxCount/2 + 1 // 150% of max
	case "medium":
		return maxCount*4/5 + 1 // 80% of max
	default: // low
		return maxCount*2/5 + 1 // 40% of max
	}
}

// DetectConflicts checks which message cells overlap with existing contributions.
// Returns a list of date strings where conflicts exist.
func DetectConflicts(contributions map[string]int, activeDates []string) []string {
	var conflicts []string
	for _, date := range activeDates {
		if count, ok := contributions[date]; ok && count > 0 {
			conflicts = append(conflicts, date)
		}
	}
	return conflicts
}
```

**Step 5: Run tests to verify they pass**

Run: `go test ./internal/github/ -v`
Expected: All PASS

**Step 6: Commit**

```bash
git add internal/github/
git commit -m "feat: add GitHub contribution fetching, parsing, and auto-calibration"
```

---

### Task 8: CLI Commands — Generate & Preview

**Files:**
- Modify: `cmd/root.go`
- Create: `cmd/generate.go`
- Create: `cmd/preview.go`

**Step 1: Implement generate.go**

This is the core command. It orchestrates all packages to generate the commits.

```go
// cmd/generate.go
package cmd

import (
	"fmt"
	"os"
	"time"

	"github.com/spf13/cobra"
	"github.com/user/github-activity/internal/font"
	gitpkg "github.com/user/github-activity/internal/git"
	"github.com/user/github-activity/internal/github"
	"github.com/user/github-activity/internal/grid"
	"github.com/user/github-activity/internal/preview"
)

var generateCmd = &cobra.Command{
	Use:   "generate [message]",
	Short: "Generate backdated commits to render a message on the contribution graph",
	Args:  cobra.ExactArgs(1),
	RunE:  runGenerate,
}

func init() {
	rootCmd.AddCommand(generateCmd)
	// Also make generate the default command behavior
}

func runGenerate(cmd *cobra.Command, args []string) error {
	message := args[0]
	year, _ := cmd.Flags().GetInt("year")
	output, _ := cmd.Flags().GetString("output")
	alignStr, _ := cmd.Flags().GetString("align")
	padding, _ := cmd.Flags().GetInt("padding")
	overflowStr, _ := cmd.Flags().GetString("overflow")
	showPreview, _ := cmd.Flags().GetBool("preview")
	username, _ := cmd.Flags().GetString("username")
	contrastStr, _ := cmd.Flags().GetString("contrast")
	commitsPerDay, _ := cmd.Flags().GetInt("commits-per-day")
	authorName, _ := cmd.Flags().GetString("name")
	authorEmail, _ := cmd.Flags().GetString("email")
	push, _ := cmd.Flags().GetBool("push")
	remote, _ := cmd.Flags().GetString("remote")

	align, err := grid.ParseAlignment(alignStr)
	if err != nil {
		return err
	}
	overflow, err := grid.ParseOverflow(overflowStr)
	if err != nil {
		return err
	}

	// Check output directory
	if gitpkg.HasState(output) {
		return fmt.Errorf("output directory %q already has a github-activity repo; use 'update' command instead", output)
	}
	if info, err := os.Stat(output); err == nil && info.IsDir() {
		// Directory exists but isn't ours — check if it's empty
		entries, _ := os.ReadDir(output)
		if len(entries) > 0 {
			return fmt.Errorf("output directory %q already exists and is not empty; use a different path or clear it first", output)
		}
	}

	// Render message to grid
	g, err := grid.RenderMessage(message, grid.RenderOptions{
		Align:    align,
		Padding:  padding,
		Overflow: overflow,
	})
	if err != nil {
		return fmt.Errorf("rendering message: %w", err)
	}

	// Show preview
	if showPreview {
		fmt.Print(preview.RenderASCIIWithHeader(g, message, year))
	}

	// Auto-calibrate if username provided
	if commitsPerDay == 0 {
		if username != "" {
			fmt.Printf("Fetching contribution data for %s...\n", username)
			data, err := github.FetchContributions(username, year)
			if err != nil {
				fmt.Fprintf(os.Stderr, "Warning: could not fetch contributions: %v\nFalling back to default intensity.\n", err)
				commitsPerDay = github.CalibrateCommitsPerDay(nil, contrastStr)
			} else {
				contributions, err := github.ParseContributionData(data)
				if err != nil {
					fmt.Fprintf(os.Stderr, "Warning: could not parse contributions: %v\n", err)
					commitsPerDay = github.CalibrateCommitsPerDay(nil, contrastStr)
				} else {
					commitsPerDay = github.CalibrateCommitsPerDay(contributions, contrastStr)
					fmt.Printf("Auto-calibrated: %d commits per active day (contrast: %s)\n", commitsPerDay, contrastStr)
				}
			}
		} else {
			commitsPerDay = github.CalibrateCommitsPerDay(nil, contrastStr)
		}
	}

	// Resolve author info
	if authorName == "" || authorEmail == "" {
		return fmt.Errorf("--name and --email are required (or set git config user.name and user.email)")
	}

	// Initialize repo
	fmt.Printf("Creating repository at %s...\n", output)
	if err := gitpkg.InitRepo(output); err != nil {
		return fmt.Errorf("initializing repo: %w", err)
	}
	if err := gitpkg.RenameBranch(output, "main"); err != nil {
		// Ignore — branch rename may fail on fresh repo before first commit
	}

	// Generate commits
	yearStart := grid.YearStartDate(year)
	activeCells := g.ActiveCells()
	totalCommits := len(activeCells) * commitsPerDay
	fmt.Printf("Generating %d commits (%d active days x %d commits/day)...\n",
		totalCommits, len(activeCells), commitsPerDay)

	commitCount := 0
	for _, cell := range activeCells {
		col, row := cell[0], cell[1]
		date := grid.CellToDate(yearStart, col, row)
		if !grid.DateInYear(date, year) {
			continue
		}
		for i := 0; i < commitsPerDay; i++ {
			commitDate := date.Add(time.Duration(i) * time.Minute)
			msg := fmt.Sprintf("activity: %s (%d/%d)", date.Format("2006-01-02"), i+1, commitsPerDay)
			if err := gitpkg.CreateBackdatedCommit(output, commitDate, authorName, authorEmail, msg); err != nil {
				return fmt.Errorf("creating commit for %s: %w", date.Format("2006-01-02"), err)
			}
			commitCount++
		}
	}

	// Rename branch to main after first commit
	if err := gitpkg.RenameBranch(output, "main"); err != nil {
		fmt.Fprintf(os.Stderr, "Warning: could not rename branch to main: %v\n", err)
	}

	// Save state
	if err := gitpkg.SaveState(output, gitpkg.State{
		Message:       message,
		Year:          year,
		CommitsPerDay: commitsPerDay,
		Align:         alignStr,
		Version:       "1.0.0",
	}); err != nil {
		fmt.Fprintf(os.Stderr, "Warning: could not save state: %v\n", err)
	}

	fmt.Printf("Done! Generated %d commits in %s\n", commitCount, output)

	// Push if requested
	if push {
		if remote == "" {
			return fmt.Errorf("--remote is required when using --push")
		}
		fmt.Printf("Pushing to %s...\n", remote)
		if err := gitpkg.AddRemote(output, remote); err != nil {
			return fmt.Errorf("adding remote: %w", err)
		}
		if err := gitpkg.Push(output, false); err != nil {
			return fmt.Errorf("pushing: %w", err)
		}
		fmt.Println("Pushed successfully!")
	}

	return nil
}
```

**Step 2: Implement preview.go command**

```go
// cmd/preview.go
package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
	"github.com/user/github-activity/internal/grid"
	"github.com/user/github-activity/internal/preview"
)

var previewCmd = &cobra.Command{
	Use:   "preview [message]",
	Short: "Preview how a message will look on the contribution graph without generating commits",
	Args:  cobra.ExactArgs(1),
	RunE:  runPreview,
}

func init() {
	rootCmd.AddCommand(previewCmd)
}

func runPreview(cmd *cobra.Command, args []string) error {
	message := args[0]
	year, _ := cmd.Flags().GetInt("year")
	alignStr, _ := cmd.Flags().GetString("align")
	padding, _ := cmd.Flags().GetInt("padding")
	overflowStr, _ := cmd.Flags().GetString("overflow")

	align, err := grid.ParseAlignment(alignStr)
	if err != nil {
		return err
	}
	overflow, err := grid.ParseOverflow(overflowStr)
	if err != nil {
		return err
	}

	g, err := grid.RenderMessage(message, grid.RenderOptions{
		Align:    align,
		Padding:  padding,
		Overflow: overflow,
	})
	if err != nil {
		return fmt.Errorf("rendering message: %w", err)
	}

	fmt.Print(preview.RenderASCIIWithHeader(g, message, year))
	return nil
}
```

**Step 3: Update root.go with global flags**

```go
// cmd/root.go
package cmd

import (
	"time"

	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "github-activity",
	Short: "Write messages on your GitHub contribution graph",
	Long:  "A CLI tool that generates backdated git commits to render custom messages as pixel art on GitHub's contribution graph.",
}

// Execute runs the root command.
func Execute() error {
	return rootCmd.Execute()
}

func init() {
	pf := rootCmd.PersistentFlags()
	pf.Int("year", time.Now().Year(), "Target year for the contribution graph")
	pf.String("output", "./github-activity-repo", "Path for the generated git repo")
	pf.Bool("push", false, "Auto-push to GitHub after generating")
	pf.Bool("force", false, "Allow force-push (for update/clear)")
	pf.String("remote", "", "GitHub remote URL")
	pf.String("overflow", "truncate", "Overflow mode: truncate, error, multi-year")
	pf.Bool("preview", true, "Show ASCII preview before generating")
	pf.String("email", "", "Commit author email")
	pf.String("name", "", "Commit author name")
	pf.String("username", "", "GitHub username for auto-calibration")
	pf.String("align", "left", "Message alignment: left, center, right")
	pf.Int("padding", 1, "Column spacing between characters")
	pf.Int("start-week", 0, "Manual start week column (0=auto)")
	pf.String("contrast", "high", "Commit intensity: high, medium, low")
	pf.Int("commits-per-day", 0, "Manual override for commits per active day (0=auto)")
}
```

**Step 4: Verify it compiles**

Run: `go build -o github-activity . && ./github-activity preview "HI" --year 2025`
Expected: ASCII preview output showing "HI"

**Step 5: Commit**

```bash
git add cmd/
git commit -m "feat: add generate and preview CLI commands with all flags"
```

---

### Task 9: CLI Commands — Profile, Update, Clear

**Files:**
- Create: `cmd/profile.go`
- Create: `cmd/update.go`
- Create: `cmd/clear.go`

**Step 1: Implement profile.go**

```go
// cmd/profile.go
package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
	"github.com/user/github-activity/internal/github"
	"github.com/user/github-activity/internal/grid"
	"github.com/user/github-activity/internal/preview"
)

var profileCmd = &cobra.Command{
	Use:   "profile [username]",
	Short: "Fetch and display a GitHub user's current contribution graph",
	Args:  cobra.ExactArgs(1),
	RunE:  runProfile,
}

func init() {
	rootCmd.AddCommand(profileCmd)
}

func runProfile(cmd *cobra.Command, args []string) error {
	username := args[0]
	year, _ := cmd.Flags().GetInt("year")

	fmt.Printf("Fetching contribution graph for %s (%d)...\n", username, year)

	data, err := github.FetchContributions(username, year)
	if err != nil {
		return fmt.Errorf("fetching contributions: %w", err)
	}

	contributions, err := github.ParseContributionData(data)
	if err != nil {
		return fmt.Errorf("parsing contributions: %w", err)
	}

	// Build a grid from the contribution data
	yearStart := grid.YearStartDate(year)
	var g grid.Grid
	for col := 0; col < grid.GridColumns(); col++ {
		for row := 0; row < grid.GridRows(); row++ {
			date := grid.CellToDate(yearStart, col, row)
			dateStr := date.Format("2006-01-02")
			if count, ok := contributions[dateStr]; ok && count > 0 {
				g[row][col] = true
			}
		}
	}

	fmt.Print(preview.RenderASCIIWithHeader(g, fmt.Sprintf("%s's activity", username), year))

	// Print stats
	totalDays := 0
	totalContribs := 0
	maxDay := 0
	for _, count := range contributions {
		if count > 0 {
			totalDays++
			totalContribs += count
		}
		if count > maxDay {
			maxDay = count
		}
	}
	fmt.Printf("Stats: %d active days, %d total contributions, max %d in a day\n",
		totalDays, totalContribs, maxDay)

	return nil
}
```

**Step 2: Implement update.go**

```go
// cmd/update.go
package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
	gitpkg "github.com/user/github-activity/internal/git"
)

var updateCmd = &cobra.Command{
	Use:   "update [message]",
	Short: "Update the message in an existing github-activity repo",
	Args:  cobra.ExactArgs(1),
	RunE:  runUpdate,
}

func init() {
	rootCmd.AddCommand(updateCmd)
}

func runUpdate(cmd *cobra.Command, args []string) error {
	output, _ := cmd.Flags().GetString("output")
	force, _ := cmd.Flags().GetBool("force")

	if !gitpkg.HasState(output) {
		return fmt.Errorf("no github-activity repo found at %q; use 'generate' first", output)
	}

	oldState, err := gitpkg.LoadState(output)
	if err != nil {
		return fmt.Errorf("reading state: %w", err)
	}
	fmt.Printf("Current message: %q (year %d)\n", oldState.Message, oldState.Year)

	// Remove the old repo contents
	if err := os.RemoveAll(output); err != nil {
		return fmt.Errorf("removing old repo: %w", err)
	}

	// Re-run generate with the new message
	fmt.Println("Regenerating with new message...")
	if err := runGenerate(cmd, args); err != nil {
		return err
	}

	// Force push if --push is set
	push, _ := cmd.Flags().GetBool("push")
	remote, _ := cmd.Flags().GetString("remote")
	if push && force {
		if remote == "" {
			return fmt.Errorf("--remote is required when using --push")
		}
		fmt.Printf("Force-pushing to %s...\n", remote)
		if err := gitpkg.AddRemote(output, remote); err != nil {
			return fmt.Errorf("adding remote: %w", err)
		}
		if err := gitpkg.Push(output, true); err != nil {
			return fmt.Errorf("force-pushing: %w", err)
		}
		fmt.Println("Force-pushed successfully!")
	} else if push && !force {
		return fmt.Errorf("--force is required to push an update (this will overwrite the remote)")
	}

	return nil
}
```

**Step 3: Implement clear.go**

```go
// cmd/clear.go
package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
	gitpkg "github.com/user/github-activity/internal/git"
)

var clearCmd = &cobra.Command{
	Use:   "clear",
	Short: "Remove all generated commits from the github-activity repo",
	RunE:  runClear,
}

func init() {
	rootCmd.AddCommand(clearCmd)
}

func runClear(cmd *cobra.Command, args []string) error {
	output, _ := cmd.Flags().GetString("output")
	force, _ := cmd.Flags().GetBool("force")
	push, _ := cmd.Flags().GetBool("push")
	remote, _ := cmd.Flags().GetString("remote")

	if !gitpkg.HasState(output) {
		return fmt.Errorf("no github-activity repo found at %q", output)
	}

	state, err := gitpkg.LoadState(output)
	if err != nil {
		return fmt.Errorf("reading state: %w", err)
	}
	fmt.Printf("Clearing message: %q (year %d)\n", state.Message, state.Year)

	// Remove the repo directory
	if err := os.RemoveAll(output); err != nil {
		return fmt.Errorf("removing repo: %w", err)
	}
	fmt.Printf("Removed %s\n", output)

	// If push+force, create an empty repo and force-push to overwrite remote
	if push && force {
		if remote == "" {
			return fmt.Errorf("--remote is required when using --push")
		}
		fmt.Println("Creating empty repo and force-pushing to clear remote...")
		if err := gitpkg.InitRepo(output); err != nil {
			return fmt.Errorf("creating empty repo: %w", err)
		}
		if err := gitpkg.AddRemote(output, remote); err != nil {
			return fmt.Errorf("adding remote: %w", err)
		}
		// Create one empty commit so we can push
		if err := gitpkg.CreateBackdatedCommit(output,
			state.CreatedAt, "github-activity", "noreply@github.com", "clear"); err != nil {
			return fmt.Errorf("creating empty commit: %w", err)
		}
		if err := gitpkg.RenameBranch(output, "main"); err != nil {
			// ignore
		}
		if err := gitpkg.Push(output, true); err != nil {
			return fmt.Errorf("force-pushing: %w", err)
		}
		fmt.Println("Remote cleared via force-push!")
	} else if push && !force {
		return fmt.Errorf("--force is required to clear the remote")
	}

	return nil
}
```

**Step 4: Verify all commands compile**

Run: `go build -o github-activity .`
Expected: Binary builds successfully

**Step 5: Verify commands show up in help**

Run: `./github-activity --help`
Expected: Lists generate, preview, profile, update, clear subcommands

**Step 6: Commit**

```bash
git add cmd/
git commit -m "feat: add profile, update, and clear CLI commands"
```

---

### Task 10: TUI Mode — Interactive Bubble Tea Application

**Files:**
- Create: `internal/tui/app.go`
- Modify: `cmd/root.go` (add TUI launch when no args)

**Step 1: Install Bubble Tea and Lip Gloss dependencies**

Run: `go get github.com/charmbracelet/bubbletea github.com/charmbracelet/lipgloss`

**Step 2: Implement app.go**

```go
// internal/tui/app.go
package tui

import (
	"fmt"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/user/github-activity/internal/grid"
	"github.com/user/github-activity/internal/preview"
)

// Config holds the final configuration from the TUI session.
type Config struct {
	Message       string
	Year          int
	Align         string
	Padding       int
	Overflow      string
	Output        string
	AuthorName    string
	AuthorEmail   string
	CommitsPerDay int
	Username      string
	Contrast      string
	Confirmed     bool
}

type step int

const (
	stepMessage step = iota
	stepYear
	stepOptions
	stepPreview
	stepConfirm
)

type model struct {
	step         step
	message      string
	year         int
	align        string
	padding      int
	overflow     string
	output       string
	authorName   string
	authorEmail  string
	username     string
	contrast     string
	cursor       int
	confirmed    bool
	quitting     bool
	err          error
	previewGrid  grid.Grid
}

var (
	titleStyle  = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("205"))
	labelStyle  = lipgloss.NewStyle().Foreground(lipgloss.Color("241"))
	activeStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("86"))
	errorStyle  = lipgloss.NewStyle().Foreground(lipgloss.Color("196"))
)

// NewModel creates a new TUI model.
func NewModel() model {
	return model{
		step:     stepMessage,
		year:     time.Now().Year(),
		align:    "left",
		padding:  1,
		overflow: "truncate",
		output:   "./github-activity-repo",
		contrast: "high",
	}
}

func (m model) Init() tea.Cmd {
	return nil
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c", "q":
			m.quitting = true
			return m, tea.Quit
		case "enter":
			return m.handleEnter()
		case "backspace":
			if m.step == stepMessage && len(m.message) > 0 {
				m.message = m.message[:len(m.message)-1]
				m.updatePreview()
			}
		case "tab":
			if m.step == stepOptions {
				m.cursor = (m.cursor + 1) % 3 // cycle through align options
			}
		default:
			if m.step == stepMessage && len(msg.String()) == 1 {
				m.message += msg.String()
				m.updatePreview()
			}
		}
	}
	return m, nil
}

func (m *model) handleEnter() (tea.Model, tea.Cmd) {
	switch m.step {
	case stepMessage:
		if strings.TrimSpace(m.message) == "" {
			m.err = fmt.Errorf("message cannot be empty")
			return m, nil
		}
		m.err = nil
		m.step = stepYear
	case stepYear:
		m.step = stepOptions
	case stepOptions:
		aligns := []string{"left", "center", "right"}
		m.align = aligns[m.cursor]
		m.updatePreview()
		m.step = stepPreview
	case stepPreview:
		m.step = stepConfirm
	case stepConfirm:
		m.confirmed = true
		return m, tea.Quit
	}
	return m, nil
}

func (m *model) updatePreview() {
	if strings.TrimSpace(m.message) == "" {
		return
	}
	align, _ := grid.ParseAlignment(m.align)
	overflow, _ := grid.ParseOverflow(m.overflow)
	g, err := grid.RenderMessage(m.message, grid.RenderOptions{
		Align:    align,
		Padding:  m.padding,
		Overflow: overflow,
	})
	if err == nil {
		m.previewGrid = g
	}
}

func (m model) View() string {
	if m.quitting {
		return "Cancelled.\n"
	}

	var sb strings.Builder
	sb.WriteString(titleStyle.Render("  GitHub Activity — Interactive Mode") + "\n\n")

	switch m.step {
	case stepMessage:
		sb.WriteString(labelStyle.Render("  Enter your message:") + "\n")
		sb.WriteString(activeStyle.Render(fmt.Sprintf("  > %s█", m.message)) + "\n")
		if m.err != nil {
			sb.WriteString(errorStyle.Render(fmt.Sprintf("  %v", m.err)) + "\n")
		}
		sb.WriteString("\n")
		if strings.TrimSpace(m.message) != "" {
			sb.WriteString(labelStyle.Render("  Live preview:") + "\n")
			sb.WriteString(preview.RenderASCII(m.previewGrid))
		}
	case stepYear:
		sb.WriteString(fmt.Sprintf("  Message: %s\n", activeStyle.Render(m.message)))
		sb.WriteString(labelStyle.Render(fmt.Sprintf("  Year: %d (press Enter to confirm)", m.year)) + "\n")
	case stepOptions:
		sb.WriteString(fmt.Sprintf("  Message: %s\n", activeStyle.Render(m.message)))
		sb.WriteString(fmt.Sprintf("  Year: %d\n", m.year))
		sb.WriteString(labelStyle.Render("  Alignment (Tab to cycle, Enter to select):") + "\n")
		aligns := []string{"left", "center", "right"}
		for i, a := range aligns {
			prefix := "  "
			if i == m.cursor {
				prefix = activeStyle.Render("> ")
			}
			sb.WriteString(fmt.Sprintf("  %s%s\n", prefix, a))
		}
	case stepPreview:
		sb.WriteString(fmt.Sprintf("  Message: %s | Year: %d | Align: %s\n\n",
			activeStyle.Render(m.message), m.year, m.align))
		sb.WriteString(labelStyle.Render("  Final preview:") + "\n")
		sb.WriteString(preview.RenderASCII(m.previewGrid))
		sb.WriteString("\n" + labelStyle.Render("  Press Enter to continue") + "\n")
	case stepConfirm:
		sb.WriteString(fmt.Sprintf("  Message: %s | Year: %d | Align: %s\n",
			activeStyle.Render(m.message), m.year, m.align))
		sb.WriteString(fmt.Sprintf("  Output: %s\n\n", m.output))
		sb.WriteString(activeStyle.Render("  Press Enter to generate commits") + "\n")
	}

	sb.WriteString("\n" + labelStyle.Render("  q/ctrl+c: quit") + "\n")
	return sb.String()
}

// GetConfig returns the final configuration from the TUI session.
func (m model) GetConfig() Config {
	return Config{
		Message:    m.message,
		Year:       m.year,
		Align:      m.align,
		Padding:    m.padding,
		Overflow:   m.overflow,
		Output:     m.output,
		AuthorName: m.authorName,
		AuthorEmail: m.authorEmail,
		Username:   m.username,
		Contrast:   m.contrast,
		Confirmed:  m.confirmed,
	}
}

// Run starts the TUI application and returns the final config.
func Run() (Config, error) {
	m := NewModel()
	p := tea.NewProgram(m)
	finalModel, err := p.Run()
	if err != nil {
		return Config{}, fmt.Errorf("running TUI: %w", err)
	}
	fm := finalModel.(model)
	return fm.GetConfig(), nil
}
```

**Step 3: Update root.go to launch TUI when no subcommand given**

Add to `cmd/root.go`'s `init()`:

```go
rootCmd.RunE = func(cmd *cobra.Command, args []string) error {
	interactive, _ := cmd.Flags().GetBool("interactive")
	if interactive || len(args) == 0 {
		// Launch TUI mode
		config, err := tui.Run()
		if err != nil {
			return err
		}
		if !config.Confirmed {
			fmt.Println("Cancelled.")
			return nil
		}
		// Execute generate with TUI config
		cmd.SetArgs([]string{"generate", config.Message,
			"--year", fmt.Sprintf("%d", config.Year),
			"--align", config.Align,
			"--padding", fmt.Sprintf("%d", config.Padding),
			"--overflow", config.Overflow,
			"--output", config.Output,
		})
		return cmd.Execute()
	}
	return cmd.Help()
}
```

And add the `--interactive` flag:

```go
rootCmd.Flags().Bool("interactive", false, "Launch interactive TUI mode")
```

**Step 4: Verify it compiles**

Run: `go build -o github-activity .`
Expected: Binary builds successfully

**Step 5: Commit**

```bash
git add internal/tui/ cmd/root.go
git commit -m "feat: add interactive TUI mode with Bubble Tea"
```

---

### Task 11: Integration Testing & Polish

**Files:**
- Create: `integration_test.go`

**Step 1: Write integration test**

```go
// integration_test.go
package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestIntegration_PreviewCommand(t *testing.T) {
	binary := buildBinary(t)
	cmd := exec.Command(binary, "preview", "HI", "--year", "2025")
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("preview command failed: %v\n%s", err, string(out))
	}
	output := string(out)
	if !strings.Contains(output, "█") {
		t.Error("expected filled blocks in preview output")
	}
	if !strings.Contains(output, "HI") {
		t.Error("expected message in preview header")
	}
}

func TestIntegration_GenerateCommand(t *testing.T) {
	binary := buildBinary(t)
	outputDir := filepath.Join(t.TempDir(), "test-repo")
	cmd := exec.Command(binary, "generate", "HI",
		"--year", "2025",
		"--output", outputDir,
		"--name", "Test User",
		"--email", "test@example.com",
		"--commits-per-day", "1",
		"--preview=false",
	)
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("generate command failed: %v\n%s", err, string(out))
	}

	// Verify .git exists
	if _, err := os.Stat(filepath.Join(outputDir, ".git")); err != nil {
		t.Fatal("expected .git directory in output")
	}

	// Verify state file exists
	if _, err := os.Stat(filepath.Join(outputDir, ".github-activity.json")); err != nil {
		t.Fatal("expected .github-activity.json in output")
	}

	// Verify commits exist
	gitCmd := exec.Command("git", "log", "--oneline")
	gitCmd.Dir = outputDir
	gitOut, err := gitCmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git log failed: %v", err)
	}
	lines := strings.Split(strings.TrimSpace(string(gitOut)), "\n")
	if len(lines) < 1 {
		t.Error("expected at least one commit")
	}
}

func buildBinary(t *testing.T) string {
	t.Helper()
	binary := filepath.Join(t.TempDir(), "github-activity")
	cmd := exec.Command("go", "build", "-o", binary, ".")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("build failed: %v\n%s", err, string(out))
	}
	return binary
}
```

**Step 2: Run integration tests**

Run: `go test -v -run TestIntegration`
Expected: All PASS

**Step 3: Run all tests**

Run: `make test`
Expected: All packages PASS

**Step 4: Commit**

```bash
git add integration_test.go
git commit -m "test: add integration tests for preview and generate commands"
```

---

### Task 12: Linting & Final Quality Pass

**Step 1: Add golangci-lint config**

Create `.golangci.yml`:

```yaml
linters:
  enable:
    - errcheck
    - govet
    - staticcheck
    - unused
    - gosimple
    - ineffassign
    - typecheck
    - gofmt
    - goimports

linters-settings:
  errcheck:
    check-type-assertions: true
  govet:
    enable-all: true

issues:
  exclude-use-default: false
```

**Step 2: Run linter and fix issues**

Run: `golangci-lint run ./...`
Expected: Fix any issues found

**Step 3: Run full test suite one final time**

Run: `make test`
Expected: All PASS

**Step 4: Commit**

```bash
git add .golangci.yml
git commit -m "chore: add golangci-lint configuration"
```

---

## Summary

| Task | Description | Est. Commits |
|------|-------------|-------------|
| 1 | Project scaffolding | 1 |
| 2 | Font package — 5x7 bitmaps | 1 |
| 3 | Grid — calendar date mapping | 1 |
| 4 | Grid — message rendering | 1 |
| 5 | Preview — ASCII rendering | 1 |
| 6 | Git — core operations + state | 1 |
| 7 | GitHub — contribution fetching + calibration | 1 |
| 8 | CLI — generate + preview commands | 1 |
| 9 | CLI — profile, update, clear commands | 1 |
| 10 | TUI — interactive Bubble Tea mode | 1 |
| 11 | Integration testing | 1 |
| 12 | Linting & quality pass | 1 |

**Total: 12 tasks, ~12 commits**
