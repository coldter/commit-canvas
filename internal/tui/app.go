// internal/tui/app.go
package tui

import (
	"fmt"
	"strconv"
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
	stepAuthorName
	stepAuthorEmail
	stepYear
	stepAlign
	stepPreview
	stepConfirm
)

type model struct {
	step        step
	message     string
	yearInput   string // raw text input for year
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
	titleStyle   = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("205"))
	labelStyle   = lipgloss.NewStyle().Foreground(lipgloss.Color("241"))
	activeStyle  = lipgloss.NewStyle().Foreground(lipgloss.Color("86"))
	errorStyle   = lipgloss.NewStyle().Foreground(lipgloss.Color("196"))
	successStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("82"))
	dimStyle     = lipgloss.NewStyle().Foreground(lipgloss.Color("239"))
)

func newModel() model {
	return model{
		step:     stepMessage,
		year:     0,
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
		case "esc":
			return m.handleBack()
		case "enter":
			return m.handleEnter()
		case "backspace":
			m.handleBackspace()
		case "tab":
			if m.step == stepAlign {
				m.cursor = (m.cursor + 1) % 3
			}
		case "shift+tab":
			if m.step == stepAlign {
				m.cursor = (m.cursor + 2) % 3 // wrap backwards
			}
		default:
			m.handleTyping(msg.String())
		}
	}
	return m, nil
}

func (m *model) handleTyping(key string) {
	if len(key) != 1 {
		return
	}
	switch m.step {
	case stepMessage:
		if key == "q" || (key >= " " && key <= "~") {
			m.message += key
			m.updatePreview()
		}
	case stepAuthorName:
		m.authorName += key
	case stepAuthorEmail:
		m.authorEmail += key
	case stepYear:
		// Only accept digits
		if key >= "0" && key <= "9" {
			m.yearInput += key
		}
	}
}

func (m *model) handleBackspace() {
	switch m.step {
	case stepMessage:
		if len(m.message) > 0 {
			runes := []rune(m.message)
			m.message = string(runes[:len(runes)-1])
			m.updatePreview()
		}
	case stepAuthorName:
		if len(m.authorName) > 0 {
			m.authorName = m.authorName[:len(m.authorName)-1]
		}
	case stepAuthorEmail:
		if len(m.authorEmail) > 0 {
			m.authorEmail = m.authorEmail[:len(m.authorEmail)-1]
		}
	case stepYear:
		if len(m.yearInput) > 0 {
			m.yearInput = m.yearInput[:len(m.yearInput)-1]
		}
	}
}

func (m *model) handleBack() (tea.Model, tea.Cmd) {
	m.err = nil
	switch m.step {
	case stepMessage:
		// Can't go back from first step — quit instead
		m.quitting = true
		return m, tea.Quit
	case stepAuthorName:
		m.step = stepMessage
	case stepAuthorEmail:
		m.step = stepAuthorName
	case stepYear:
		m.step = stepAuthorEmail
	case stepAlign:
		m.step = stepYear
		m.cursor = 0
	case stepPreview:
		m.step = stepAlign
	case stepConfirm:
		m.step = stepPreview
	}
	return m, nil
}

func (m *model) handleEnter() (tea.Model, tea.Cmd) {
	m.err = nil
	switch m.step {
	case stepMessage:
		if strings.TrimSpace(m.message) == "" {
			m.err = fmt.Errorf("message cannot be empty")
			return m, nil
		}
		m.step = stepAuthorName
	case stepAuthorName:
		if strings.TrimSpace(m.authorName) == "" {
			m.err = fmt.Errorf("author name is required")
			return m, nil
		}
		m.step = stepAuthorEmail
	case stepAuthorEmail:
		if strings.TrimSpace(m.authorEmail) == "" {
			m.err = fmt.Errorf("author email is required")
			return m, nil
		}
		m.step = stepYear
	case stepYear:
		if m.yearInput == "" {
			m.year = 0 // rolling window
		} else {
			y, err := strconv.Atoi(m.yearInput)
			if err != nil || y < 2000 || y > 2100 {
				m.err = fmt.Errorf("enter a valid year (2000-2100) or leave empty for rolling window")
				return m, nil
			}
			m.year = y
		}
		m.step = stepAlign
	case stepAlign:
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

func (m model) yearDisplay() string {
	if m.year == 0 {
		return "Last year (rolling window)"
	}
	return fmt.Sprintf("%d", m.year)
}

func (m model) View() string {
	if m.quitting {
		return "Cancelled.\n"
	}

	var sb strings.Builder
	sb.WriteString(titleStyle.Render("  GitHub Activity — Interactive Mode") + "\n\n")

	switch m.step {
	case stepMessage:
		maxChars := grid.MaxCharsPerYear(m.padding)
		sb.WriteString(labelStyle.Render("  Step 1/6 — Enter your message") + "\n")
		sb.WriteString(dimStyle.Render(fmt.Sprintf("  A-Z 0-9 space - . !  (max %d characters)", maxChars)) + "\n\n")
		sb.WriteString(activeStyle.Render(fmt.Sprintf("  > %s", m.message)) + "█")
		charCount := len([]rune(strings.ToUpper(m.message)))
		if charCount > 0 {
			color := dimStyle
			if charCount > maxChars {
				color = errorStyle
			}
			sb.WriteString(color.Render(fmt.Sprintf("  %d/%d", charCount, maxChars)))
		}
		sb.WriteString("\n")
		if m.err != nil {
			sb.WriteString(errorStyle.Render(fmt.Sprintf("  %v", m.err)) + "\n")
		}
		if strings.TrimSpace(m.message) != "" {
			sb.WriteString("\n" + labelStyle.Render("  Live preview:") + "\n")
			sb.WriteString(preview.RenderASCII(m.previewGrid))
		}

	case stepAuthorName:
		m.viewSummaryLine(&sb, "Message", m.message)
		sb.WriteString(labelStyle.Render("  Step 2/6 — Git author name") + "\n\n")
		sb.WriteString(activeStyle.Render(fmt.Sprintf("  > %s", m.authorName)) + "█\n")
		if m.err != nil {
			sb.WriteString(errorStyle.Render(fmt.Sprintf("  %v", m.err)) + "\n")
		}

	case stepAuthorEmail:
		m.viewSummaryLine(&sb, "Message", m.message)
		m.viewSummaryLine(&sb, "Author", m.authorName)
		sb.WriteString(labelStyle.Render("  Step 3/6 — Git author email") + "\n\n")
		sb.WriteString(activeStyle.Render(fmt.Sprintf("  > %s", m.authorEmail)) + "█\n")
		if m.err != nil {
			sb.WriteString(errorStyle.Render(fmt.Sprintf("  %v", m.err)) + "\n")
		}

	case stepYear:
		m.viewSummaryLine(&sb, "Message", m.message)
		m.viewSummaryLine(&sb, "Author", fmt.Sprintf("%s <%s>", m.authorName, m.authorEmail))
		sb.WriteString(labelStyle.Render("  Step 4/6 — Target year") + "\n")
		sb.WriteString(dimStyle.Render("  Leave empty for rolling window (GitHub default), or type a year") + "\n\n")
		display := m.yearInput
		if display == "" {
			display = dimStyle.Render("rolling window")
		}
		sb.WriteString(activeStyle.Render(fmt.Sprintf("  > %s", display)) + "█\n")
		if m.err != nil {
			sb.WriteString(errorStyle.Render(fmt.Sprintf("  %v", m.err)) + "\n")
		}

	case stepAlign:
		m.viewSummaryLine(&sb, "Message", m.message)
		m.viewSummaryLine(&sb, "Author", fmt.Sprintf("%s <%s>", m.authorName, m.authorEmail))
		m.viewSummaryLine(&sb, "Year", m.yearDisplay())
		sb.WriteString(labelStyle.Render("  Step 5/6 — Message alignment") + "\n")
		sb.WriteString(dimStyle.Render("  Tab to cycle, Enter to select") + "\n\n")
		aligns := []string{"left", "center", "right"}
		for i, a := range aligns {
			if i == m.cursor {
				sb.WriteString(activeStyle.Render(fmt.Sprintf("  > %s", a)) + "\n")
			} else {
				sb.WriteString(fmt.Sprintf("    %s\n", a))
			}
		}

	case stepPreview:
		m.viewSummaryLine(&sb, "Message", m.message)
		m.viewSummaryLine(&sb, "Author", fmt.Sprintf("%s <%s>", m.authorName, m.authorEmail))
		m.viewSummaryLine(&sb, "Year", m.yearDisplay())
		m.viewSummaryLine(&sb, "Align", m.align)
		sb.WriteString("\n" + labelStyle.Render("  Step 6/6 — Preview") + "\n\n")
		sb.WriteString(preview.RenderASCII(m.previewGrid))
		sb.WriteString("\n" + labelStyle.Render("  Press Enter to continue to confirmation") + "\n")

	case stepConfirm:
		sb.WriteString(successStyle.Render("  Ready to generate!") + "\n\n")
		m.viewSummaryLine(&sb, "Message", m.message)
		m.viewSummaryLine(&sb, "Author", fmt.Sprintf("%s <%s>", m.authorName, m.authorEmail))
		m.viewSummaryLine(&sb, "Year", m.yearDisplay())
		m.viewSummaryLine(&sb, "Align", m.align)
		m.viewSummaryLine(&sb, "Output", m.output)
		sb.WriteString("\n" + preview.RenderASCII(m.previewGrid))
		sb.WriteString("\n" + successStyle.Render("  Press Enter to generate commits") + "\n")
	}

	sb.WriteString("\n" + dimStyle.Render("  Esc: back • Ctrl+C: quit") + "\n")
	return sb.String()
}

func (m model) viewSummaryLine(sb *strings.Builder, label, value string) {
	sb.WriteString(fmt.Sprintf("  %s %s\n", dimStyle.Render(label+":"), value))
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
