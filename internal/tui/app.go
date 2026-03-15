// internal/tui/app.go
package tui

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/user/github-activity/internal/grid"
	"github.com/user/github-activity/internal/preview"
)

// Config holds the final configuration from the TUI session.
type Config struct {
	Message     string
	Year        int
	Align       string
	Padding     int
	Overflow    string
	Output      string
	AuthorName  string
	AuthorEmail string
	Username    string
	Contrast    string
	Confirmed   bool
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
	step        step
	message     string
	year        int
	align       string
	padding     int
	overflow    string
	output      string
	authorName  string
	authorEmail string
	username    string
	contrast    string
	cursor      int
	confirmed   bool
	quitting    bool
	err         error
	previewGrid grid.Grid
}

var (
	titleStyle  = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("205"))
	labelStyle  = lipgloss.NewStyle().Foreground(lipgloss.Color("241"))
	activeStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("86"))
	errorStyle  = lipgloss.NewStyle().Foreground(lipgloss.Color("196"))
)

func newModel() model {
	return model{
		step:     stepMessage,
		year:     0, // 0 = rolling window (matches CLI default)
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
		case "ctrl+c":
			m.quitting = true
			return m, tea.Quit
		case "q":
			if m.step != stepMessage {
				m.quitting = true
				return m, tea.Quit
			}
			m.message += "q"
			m.updatePreview()
		case "enter":
			return m.handleEnter()
		case "backspace":
			if m.step == stepMessage && len(m.message) > 0 {
				runes := []rune(m.message)
				m.message = string(runes[:len(runes)-1])
				m.updatePreview()
			}
		case "tab":
			if m.step == stepOptions {
				m.cursor = (m.cursor + 1) % 3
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
		Message:     m.message,
		Year:        m.year,
		Align:       m.align,
		Padding:     m.padding,
		Overflow:    m.overflow,
		Output:      m.output,
		AuthorName:  m.authorName,
		AuthorEmail: m.authorEmail,
		Username:    m.username,
		Contrast:    m.contrast,
		Confirmed:   m.confirmed,
	}
}

// Run starts the TUI application and returns the final config.
func Run() (Config, error) {
	m := newModel()
	p := tea.NewProgram(m)
	finalModel, err := p.Run()
	if err != nil {
		return Config{}, fmt.Errorf("running TUI: %w", err)
	}
	fm, ok := finalModel.(model)
	if !ok {
		return Config{}, fmt.Errorf("unexpected model type from TUI")
	}
	return fm.GetConfig(), nil
}
