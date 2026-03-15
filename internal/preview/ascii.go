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
