// internal/tui/app.go
package tui

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/coldter/commit-canvas/internal/github"
	"github.com/coldter/commit-canvas/internal/grid"
	"github.com/coldter/commit-canvas/internal/preview"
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
	stepUsername
	stepYear
	stepAlign
	stepPreview
	stepConfirm
)

// contributionsFetched is a Bubble Tea message returned by the async fetch command.
type contributionsFetched struct {
	data []byte
	err  error
}

type model struct {
	step        step
	message     string
	yearInput   string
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

	// Overlay preview state (populated when username is provided)
	fetching    bool
	fetchErr    error
	fetchedData []byte
	baseGrid    grid.IntensityGrid
	overlayGrid grid.IntensityGrid
	hasOverlay  bool
	conflicts   int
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
		output:   "./commit-canvas-repo",
		contrast: "high",
	}
}

func (m *model) Init() tea.Cmd {
	return nil
}

func (m *model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case contributionsFetched:
		// Ignore stale results if user navigated away from preview
		if !m.fetching {
			return m, nil
		}
		m.fetching = false
		if msg.err != nil {
			m.fetchErr = msg.err
		} else {
			m.fetchedData = msg.data
			m.computeOverlay()
		}
		return m, nil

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
		case "tab", "down":
			if m.step == stepAlign {
				m.cursor = (m.cursor + 1) % 3
			}
		case "shift+tab", "up":
			if m.step == stepAlign {
				m.cursor = (m.cursor + 2) % 3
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
	if key < " " || key > "~" {
		return
	}
	switch m.step {
	case stepMessage:
		if !grid.IsUpperOrSupported(rune(key[0])) {
			m.err = fmt.Errorf("'%s' not supported — use A-Z 0-9 space - . !", key)
			return
		}
		m.err = nil
		m.message += key
		m.updatePreview()
	case stepAuthorName:
		m.authorName += key
	case stepAuthorEmail:
		m.authorEmail += key
	case stepUsername:
		m.username += key
	case stepYear:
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
			runes := []rune(m.authorName)
			m.authorName = string(runes[:len(runes)-1])
		}
	case stepAuthorEmail:
		if len(m.authorEmail) > 0 {
			runes := []rune(m.authorEmail)
			m.authorEmail = string(runes[:len(runes)-1])
		}
	case stepUsername:
		if len(m.username) > 0 {
			runes := []rune(m.username)
			m.username = string(runes[:len(runes)-1])
		}
	case stepYear:
		if len(m.yearInput) > 0 {
			m.yearInput = m.yearInput[:len(m.yearInput)-1]
		}
	}
}

func (m *model) handleBack() (*model, tea.Cmd) {
	m.err = nil
	switch m.step {
	case stepMessage:
		m.quitting = true
		return m, tea.Quit
	case stepAuthorName:
		m.step = stepMessage
	case stepAuthorEmail:
		m.step = stepAuthorName
	case stepUsername:
		m.step = stepAuthorEmail
	case stepYear:
		m.step = stepUsername
	case stepAlign:
		m.step = stepYear
		m.cursor = 0
	case stepPreview:
		m.step = stepAlign
		m.clearOverlay()
	case stepConfirm:
		m.step = stepPreview
	}
	return m, nil
}

func (m *model) clearOverlay() {
	m.fetching = false
	m.fetchErr = nil
	m.fetchedData = nil
	m.hasOverlay = false
	m.conflicts = 0
	m.baseGrid = grid.IntensityGrid{}
	m.overlayGrid = grid.IntensityGrid{}
}

func (m *model) handleEnter() (*model, tea.Cmd) {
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
		m.step = stepUsername
	case stepUsername:
		m.step = stepYear
	case stepYear:
		if m.yearInput == "" {
			m.year = 0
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
		if m.username != "" {
			m.clearOverlay()
			m.fetching = true
			return m, fetchContributionsCmd(m.username, m.year)
		}
	case stepPreview:
		if m.fetching {
			return m, nil // wait for fetch to complete
		}
		m.step = stepConfirm
	case stepConfirm:
		m.confirmed = true
		return m, tea.Quit
	}
	return m, nil
}

func fetchContributionsCmd(username string, year int) tea.Cmd {
	return func() tea.Msg {
		var data []byte
		var err error
		if year == 0 {
			data, err = github.FetchDefaultContributions(username)
		} else {
			data, err = github.FetchContributions(username, year)
		}
		return contributionsFetched{data: data, err: err}
	}
}

func (m *model) computeOverlay() {
	if m.fetchedData == nil {
		return
	}
	startDate := m.startDate()
	levels := github.ParseContributionLevels(m.fetchedData)
	m.baseGrid = grid.IntensityGrid{}
	for col := 0; col < grid.GridColumns(); col++ {
		for row := 0; row < grid.GridRows(); row++ {
			date := grid.CellToDate(startDate, col, row)
			dateStr := date.Format("2006-01-02")
			if level, ok := levels[dateStr]; ok {
				m.baseGrid[row][col] = level
			}
		}
	}
	m.overlayGrid = preview.OverlayMessageOnGrid(m.baseGrid, m.previewGrid)
	m.conflicts = 0
	for row := 0; row < grid.GridRows(); row++ {
		for col := 0; col < grid.GridColumns(); col++ {
			if m.previewGrid[row][col] && m.baseGrid[row][col] > 0 {
				m.conflicts++
			}
		}
	}
	m.hasOverlay = true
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

func (m *model) yearDisplay() string {
	if m.year == 0 {
		return "Last year (rolling window)"
	}
	return fmt.Sprintf("%d", m.year)
}

func (m *model) startDate() time.Time {
	if m.year == 0 {
		return grid.RollingStartDate()
	}
	return grid.YearStartDate(m.year)
}

func (m *model) View() string {
	if m.quitting {
		return "Cancelled.\n"
	}

	var sb strings.Builder
	sb.WriteString(titleStyle.Render("  Commit Canvas — Interactive Mode") + "\n\n")

	switch m.step {
	case stepMessage:
		maxChars := grid.MaxCharsPerYear(m.padding)
		sb.WriteString(labelStyle.Render("  Step 1/7 — Enter your message") + "\n")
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
		sb.WriteString(labelStyle.Render("  Step 2/7 — Git author name") + "\n\n")
		sb.WriteString(activeStyle.Render(fmt.Sprintf("  > %s", m.authorName)) + "█\n")
		if m.err != nil {
			sb.WriteString(errorStyle.Render(fmt.Sprintf("  %v", m.err)) + "\n")
		}

	case stepAuthorEmail:
		m.viewSummaryLine(&sb, "Message", m.message)
		m.viewSummaryLine(&sb, "Author", m.authorName)
		sb.WriteString(labelStyle.Render("  Step 3/7 — Git author email") + "\n\n")
		sb.WriteString(activeStyle.Render(fmt.Sprintf("  > %s", m.authorEmail)) + "█\n")
		if m.err != nil {
			sb.WriteString(errorStyle.Render(fmt.Sprintf("  %v", m.err)) + "\n")
		}

	case stepUsername:
		m.viewSummaryLine(&sb, "Message", m.message)
		m.viewSummaryLine(&sb, "Author", fmt.Sprintf("%s <%s>", m.authorName, m.authorEmail))
		sb.WriteString(labelStyle.Render("  Step 4/7 — GitHub username") + "\n")
		sb.WriteString(dimStyle.Render("  Optional — enables contrast auto-calibration and overlay preview") + "\n\n")
		if m.username == "" {
			sb.WriteString(activeStyle.Render("  > ") + dimStyle.Render("press Enter to skip") + "█\n")
		} else {
			sb.WriteString(activeStyle.Render(fmt.Sprintf("  > %s", m.username)) + "█\n")
		}

	case stepYear:
		m.viewSummaryLine(&sb, "Message", m.message)
		m.viewSummaryLine(&sb, "Author", fmt.Sprintf("%s <%s>", m.authorName, m.authorEmail))
		if m.username != "" {
			m.viewSummaryLine(&sb, "Username", m.username)
		}
		sb.WriteString(labelStyle.Render("  Step 5/7 — Target year") + "\n")
		sb.WriteString(dimStyle.Render("  Leave empty for rolling window (GitHub default), or type a year") + "\n\n")
		if m.yearInput == "" {
			sb.WriteString(activeStyle.Render("  > ") + dimStyle.Render("rolling window") + "█\n")
		} else {
			sb.WriteString(activeStyle.Render(fmt.Sprintf("  > %s", m.yearInput)) + "█\n")
		}
		if m.err != nil {
			sb.WriteString(errorStyle.Render(fmt.Sprintf("  %v", m.err)) + "\n")
		}

	case stepAlign:
		m.viewSummaryLine(&sb, "Message", m.message)
		m.viewSummaryLine(&sb, "Author", fmt.Sprintf("%s <%s>", m.authorName, m.authorEmail))
		if m.username != "" {
			m.viewSummaryLine(&sb, "Username", m.username)
		}
		m.viewSummaryLine(&sb, "Year", m.yearDisplay())
		sb.WriteString(labelStyle.Render("  Step 6/7 — Message alignment") + "\n")
		sb.WriteString(dimStyle.Render("  ↑↓ or Tab to cycle, Enter to select") + "\n\n")
		aligns := []string{"left", "center", "right"}
		for i, a := range aligns {
			if i == m.cursor {
				sb.WriteString(activeStyle.Render(fmt.Sprintf("  › %s", a)) + "\n")
			} else {
				sb.WriteString(fmt.Sprintf("    %s\n", a))
			}
		}

	case stepPreview:
		m.viewSummaryLine(&sb, "Message", m.message)
		m.viewSummaryLine(&sb, "Author", fmt.Sprintf("%s <%s>", m.authorName, m.authorEmail))
		if m.username != "" {
			m.viewSummaryLine(&sb, "Username", m.username)
		}
		m.viewSummaryLine(&sb, "Year", m.yearDisplay())
		m.viewSummaryLine(&sb, "Align", m.align)
		sb.WriteString("\n" + labelStyle.Render("  Step 7/7 — Preview") + "\n")

		if m.fetching {
			sb.WriteString("\n" + dimStyle.Render("  Fetching contribution data for "+m.username+"...") + "\n")
		} else if m.hasOverlay {
			startDate := m.startDate()
			sb.WriteString("\n" + labelStyle.Render("  Current activity:") + "\n")
			sb.WriteString(preview.RenderIntensity(m.baseGrid, startDate))
			sb.WriteString("\n" + labelStyle.Render("  After adding message:") + "\n")
			sb.WriteString(preview.RenderIntensity(m.overlayGrid, startDate))
			if m.conflicts > 0 {
				sb.WriteString(dimStyle.Render(fmt.Sprintf("\n  %d cells overlap with existing activity", m.conflicts)) + "\n")
			}
		} else {
			if m.fetchErr != nil {
				sb.WriteString("\n" + errorStyle.Render(fmt.Sprintf("  Could not fetch data: %v", m.fetchErr)) + "\n\n")
			} else {
				sb.WriteString("\n")
			}
			sb.WriteString(preview.RenderASCII(m.previewGrid))
		}
		sb.WriteString("\n" + labelStyle.Render("  Press Enter to continue") + "\n")

	case stepConfirm:
		sb.WriteString(successStyle.Render("  Ready to generate!") + "\n\n")
		m.viewSummaryLine(&sb, "Message", m.message)
		m.viewSummaryLine(&sb, "Author", fmt.Sprintf("%s <%s>", m.authorName, m.authorEmail))
		if m.username != "" {
			m.viewSummaryLine(&sb, "Username", m.username)
		}
		m.viewSummaryLine(&sb, "Year", m.yearDisplay())
		m.viewSummaryLine(&sb, "Align", m.align)
		m.viewSummaryLine(&sb, "Output", m.output)
		sb.WriteString("\n")
		if m.hasOverlay {
			sb.WriteString(preview.RenderIntensity(m.overlayGrid, m.startDate()))
		} else {
			sb.WriteString(preview.RenderASCII(m.previewGrid))
		}
		sb.WriteString("\n" + successStyle.Render("  Press Enter to generate commits") + "\n")
	}

	sb.WriteString("\n" + dimStyle.Render("  Esc: back • Ctrl+C: quit") + "\n")
	return sb.String()
}

func (m *model) viewSummaryLine(sb *strings.Builder, label, value string) {
	fmt.Fprintf(sb, "  %s %s\n", dimStyle.Render(label+":"), value)
}

// GetConfig returns the final configuration from the TUI session.
func (m *model) GetConfig() Config {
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
	p := tea.NewProgram(&m)
	finalModel, err := p.Run()
	if err != nil {
		return Config{}, fmt.Errorf("running TUI: %w", err)
	}
	fm, ok := finalModel.(*model)
	if !ok {
		return Config{}, fmt.Errorf("unexpected model type from TUI")
	}
	return fm.GetConfig(), nil
}
