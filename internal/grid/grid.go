// internal/grid/grid.go
package grid

import (
	"fmt"
	"strings"
	"unicode"

	"github.com/coldter/commit-canvas/internal/font"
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

// IntensityGrid stores intensity levels (0-4) for each cell, matching GitHub's shading.
type IntensityGrid [7][53]int

// MaxCharsPerYear returns the max characters that fit in one year's graph.
// Formula: N chars need N*charWidth + (N-1)*padding columns = N*(charWidth+padding) - padding.
// So N = (gridColumns + padding) / (charWidth + padding).
func MaxCharsPerYear(padding int) int {
	if padding < 0 {
		padding = 0
	}
	charCols := font.CharWidth() + padding
	return (gridColumns + padding) / charCols
}

// RenderMessage renders a text message into a contribution graph grid.
func RenderMessage(message string, opts RenderOptions) (Grid, error) {
	if strings.TrimSpace(message) == "" {
		return Grid{}, fmt.Errorf("message cannot be empty")
	}
	if opts.Padding < 0 {
		return Grid{}, fmt.Errorf("padding must be non-negative, got %d", opts.Padding)
	}

	message = strings.ToUpper(message)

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
	totalCols := len(supported)*charCols - opts.Padding

	if totalCols > gridColumns {
		switch opts.Overflow {
		case OverflowError:
			return Grid{}, fmt.Errorf("message requires %d columns but grid has %d (max %d chars with padding %d)",
				totalCols, gridColumns, MaxCharsPerYear(opts.Padding), opts.Padding)
		case OverflowTruncate, OverflowMultiYear:
			maxChars := MaxCharsPerYear(opts.Padding)
			supported = supported[:maxChars]
			totalCols = maxChars*charCols - opts.Padding
		}
	}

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
		if opts.StartWeek+totalCols > gridColumns {
			return Grid{}, fmt.Errorf("start-week %d plus message width %d exceeds grid width %d",
				opts.StartWeek, totalCols, gridColumns)
		}
		offset = opts.StartWeek
	}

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
			col += opts.Padding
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
