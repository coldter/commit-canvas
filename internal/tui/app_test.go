package tui

import (
	"fmt"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
)

func keyMsg(key string) tea.Msg {
	return tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(key)}
}

func enterMsg() tea.Msg {
	return tea.KeyMsg{Type: tea.KeyEnter}
}

func escMsg() tea.Msg {
	return tea.KeyMsg{Type: tea.KeyEsc}
}

func ctrlCMsg() tea.Msg {
	return tea.KeyMsg{Type: tea.KeyCtrlC}
}

func backspaceMsg() tea.Msg {
	return tea.KeyMsg{Type: tea.KeyBackspace}
}

func tabMsg() tea.Msg {
	return tea.KeyMsg{Type: tea.KeyTab}
}

func shiftTabMsg() tea.Msg {
	return tea.KeyMsg{Type: tea.KeyShiftTab}
}

func newTestModel() *model {
	m := newModel()
	return &m
}

func send(m *model, msg tea.Msg) (*model, tea.Cmd) {
	result, cmd := m.Update(msg)
	rm, _ := result.(*model)
	return rm, cmd
}

func TestStepTransitions_HappyPath(t *testing.T) {
	m := newTestModel()

	if m.step != stepMessage {
		t.Fatalf("expected stepMessage, got %d", m.step)
	}

	// Step 1: type message "HI"
	m, _ = send(m, keyMsg("H"))
	m, _ = send(m, keyMsg("I"))
	if m.message != "HI" {
		t.Fatalf("expected message 'HI', got %q", m.message)
	}
	m, _ = send(m, enterMsg())
	if m.step != stepAuthorName {
		t.Fatalf("expected stepAuthorName, got %d", m.step)
	}

	// Step 2: type author name
	m, _ = send(m, keyMsg("U"))
	m, _ = send(m, keyMsg("s"))
	m, _ = send(m, enterMsg())
	if m.step != stepAuthorEmail {
		t.Fatalf("expected stepAuthorEmail, got %d", m.step)
	}

	// Step 3: type email
	for _, ch := range "a@b.c" {
		m, _ = send(m, keyMsg(string(ch)))
	}
	m, _ = send(m, enterMsg())
	if m.step != stepUsername {
		t.Fatalf("expected stepUsername, got %d", m.step)
	}

	// Step 4: skip username (press Enter)
	m, _ = send(m, enterMsg())
	if m.step != stepYear {
		t.Fatalf("expected stepYear, got %d", m.step)
	}

	// Step 5: leave year empty (rolling window)
	m, _ = send(m, enterMsg())
	if m.step != stepAlign {
		t.Fatalf("expected stepAlign, got %d", m.step)
	}
	if m.year != 0 {
		t.Fatalf("expected year 0 (rolling), got %d", m.year)
	}

	// Step 6: accept default alignment
	m, _ = send(m, enterMsg())
	if m.step != stepPreview {
		t.Fatalf("expected stepPreview, got %d", m.step)
	}

	// Step 7: preview -> confirm
	m, _ = send(m, enterMsg())
	if m.step != stepConfirm {
		t.Fatalf("expected stepConfirm, got %d", m.step)
	}

	// Confirm
	m, cmd := send(m, enterMsg())
	if !m.confirmed {
		t.Fatal("expected confirmed to be true")
	}
	if cmd == nil {
		t.Fatal("expected Quit command")
	}
}

func TestUsernameStep(t *testing.T) {
	m := newTestModel()
	m.step = stepUsername

	// Type a username
	for _, ch := range "coldter" {
		m, _ = send(m, keyMsg(string(ch)))
	}
	if m.username != "coldter" {
		t.Fatalf("expected username 'coldter', got %q", m.username)
	}

	// Enter advances to year
	m, _ = send(m, enterMsg())
	if m.step != stepYear {
		t.Fatalf("expected stepYear after username, got %d", m.step)
	}
}

func TestUsernameSkip(t *testing.T) {
	m := newTestModel()
	m.step = stepUsername

	// Enter without typing skips
	m, _ = send(m, enterMsg())
	if m.step != stepYear {
		t.Fatalf("expected stepYear, got %d", m.step)
	}
	if m.username != "" {
		t.Fatalf("expected empty username, got %q", m.username)
	}
}

func TestUsernameBackspace(t *testing.T) {
	m := newTestModel()
	m.step = stepUsername
	m.username = "abc"

	m, _ = send(m, backspaceMsg())
	if m.username != "ab" {
		t.Fatalf("expected 'ab' after backspace, got %q", m.username)
	}
}

func TestUsernameBackNavigation(t *testing.T) {
	m := newTestModel()
	m.step = stepUsername

	// Esc goes back to email
	m, _ = send(m, escMsg())
	if m.step != stepAuthorEmail {
		t.Fatalf("expected stepAuthorEmail, got %d", m.step)
	}
}

func TestYearBackGoesToUsername(t *testing.T) {
	m := newTestModel()
	m.step = stepYear

	m, _ = send(m, escMsg())
	if m.step != stepUsername {
		t.Fatalf("expected stepUsername, got %d", m.step)
	}
}

func TestContributionsFetchedMessage(t *testing.T) {
	m := newTestModel()
	m.step = stepPreview
	m.fetching = true
	m.message = "HI"
	m.updatePreview()

	// Simulate fetch error
	m, _ = send(m, contributionsFetched{err: fmt.Errorf("network error")})
	if m.fetching {
		t.Fatal("expected fetching to be false")
	}
	if m.fetchErr == nil {
		t.Fatal("expected fetchErr to be set")
	}
	if m.hasOverlay {
		t.Fatal("expected hasOverlay to be false on error")
	}
}

func TestAlignWithUsernameTriggersFetch(t *testing.T) {
	m := newTestModel()
	m.step = stepAlign
	m.message = "HI"
	m.username = "testuser"

	m, cmd := send(m, enterMsg())
	if m.step != stepPreview {
		t.Fatalf("expected stepPreview, got %d", m.step)
	}
	if !m.fetching {
		t.Fatal("expected fetching to be true when username is set")
	}
	if cmd == nil {
		t.Fatal("expected fetch command to be returned")
	}
}

func TestAlignWithoutUsernameNoFetch(t *testing.T) {
	m := newTestModel()
	m.step = stepAlign
	m.message = "HI"

	m, cmd := send(m, enterMsg())
	if m.step != stepPreview {
		t.Fatalf("expected stepPreview, got %d", m.step)
	}
	if m.fetching {
		t.Fatal("expected fetching to be false when no username")
	}
	if cmd != nil {
		t.Fatal("expected no command when no username")
	}
}

func TestPreviewEnterWhileFetchingBlocked(t *testing.T) {
	m := newTestModel()
	m.step = stepPreview
	m.fetching = true
	m.message = "HI"

	// Pressing Enter while fetching should NOT advance
	m, _ = send(m, enterMsg())
	if m.step != stepPreview {
		t.Fatalf("expected to stay on stepPreview while fetching, got %d", m.step)
	}
}

func TestStaleFetchResultIgnored(t *testing.T) {
	m := newTestModel()
	m.step = stepAlign // user navigated back
	m.fetching = false // cleared by clearOverlay

	// Stale fetch arrives — should be ignored
	m, _ = send(m, contributionsFetched{data: []byte("test")})
	if m.hasOverlay {
		t.Fatal("expected stale fetch result to be ignored")
	}
}

func TestPreviewBackClearsOverlay(t *testing.T) {
	m := newTestModel()
	m.step = stepPreview
	m.hasOverlay = true
	m.fetching = true

	m, _ = send(m, escMsg())
	if m.step != stepAlign {
		t.Fatalf("expected stepAlign, got %d", m.step)
	}
	if m.hasOverlay {
		t.Fatal("expected overlay to be cleared on back")
	}
	if m.fetching {
		t.Fatal("expected fetching to be cleared on back")
	}
}

func TestEmptyMessageRejected(t *testing.T) {
	m := newTestModel()
	m, _ = send(m, enterMsg())
	if m.step != stepMessage {
		t.Fatal("expected to stay on stepMessage with empty input")
	}
	if m.err == nil {
		t.Fatal("expected error for empty message")
	}
}

func TestEmptyAuthorNameRejected(t *testing.T) {
	m := newTestModel()
	m.message = "HI"
	m.step = stepAuthorName
	m, _ = send(m, enterMsg())
	if m.step != stepAuthorName {
		t.Fatal("expected to stay on stepAuthorName")
	}
	if m.err == nil {
		t.Fatal("expected error for empty author name")
	}
}

func TestUnsupportedCharRejected(t *testing.T) {
	m := newTestModel()
	// @ is not supported by the font
	m, _ = send(m, keyMsg("@"))
	if m.message != "" {
		t.Fatalf("expected empty message after unsupported char, got %q", m.message)
	}
	if m.err == nil {
		t.Fatal("expected error for unsupported character")
	}

	// A is supported
	m, _ = send(m, keyMsg("A"))
	if m.message != "A" {
		t.Fatalf("expected message 'A', got %q", m.message)
	}
	if m.err != nil {
		t.Fatalf("unexpected error after valid char: %v", m.err)
	}
}

func TestEmptyAuthorEmailRejected(t *testing.T) {
	m := newTestModel()
	m.message = "HI"
	m.authorName = "User"
	m.step = stepAuthorEmail
	m, _ = send(m, enterMsg())
	if m.step != stepAuthorEmail {
		t.Fatal("expected to stay on stepAuthorEmail")
	}
	if m.err == nil {
		t.Fatal("expected error for empty email")
	}
}

func TestYearInput(t *testing.T) {
	m := newTestModel()
	m.step = stepYear

	for _, ch := range "2025" {
		m, _ = send(m, keyMsg(string(ch)))
	}
	if m.yearInput != "2025" {
		t.Fatalf("expected yearInput '2025', got %q", m.yearInput)
	}

	// Non-digit should be ignored
	m, _ = send(m, keyMsg("a"))
	if m.yearInput != "2025" {
		t.Fatalf("expected yearInput still '2025', got %q", m.yearInput)
	}

	m, _ = send(m, enterMsg())
	if m.year != 2025 {
		t.Fatalf("expected year 2025, got %d", m.year)
	}
}

func TestEscGoesBack(t *testing.T) {
	m := newTestModel()
	m.message = "HI"
	m.step = stepAuthorName
	m, _ = send(m, escMsg())
	if m.step != stepMessage {
		t.Fatalf("expected Esc to go back to stepMessage, got %d", m.step)
	}
}

func TestCtrlCQuits(t *testing.T) {
	m := newTestModel()
	m, cmd := send(m, ctrlCMsg())
	if !m.quitting {
		t.Fatal("expected quitting to be true")
	}
	if cmd == nil {
		t.Fatal("expected Quit command")
	}
}

func TestQTypesInMessageStep(t *testing.T) {
	m := newTestModel()
	m, _ = send(m, keyMsg("q"))
	if m.message != "q" {
		t.Fatalf("expected message 'q', got %q", m.message)
	}
	if m.quitting {
		t.Fatal("q should not quit during message step")
	}
}

func TestTabCyclesAlignment(t *testing.T) {
	m := newTestModel()
	m.step = stepAlign
	if m.cursor != 0 {
		t.Fatal("expected cursor to start at 0")
	}

	m, _ = send(m, tabMsg())
	if m.cursor != 1 {
		t.Fatalf("expected cursor 1 after tab, got %d", m.cursor)
	}

	m, _ = send(m, shiftTabMsg())
	if m.cursor != 0 {
		t.Fatalf("expected cursor 0 after shift+tab, got %d", m.cursor)
	}
}

func TestArrowKeysCycleAlignment(t *testing.T) {
	m := newTestModel()
	m.step = stepAlign

	m, _ = send(m, tea.KeyMsg{Type: tea.KeyDown})
	if m.cursor != 1 {
		t.Fatalf("expected cursor 1 after down arrow, got %d", m.cursor)
	}

	m, _ = send(m, tea.KeyMsg{Type: tea.KeyUp})
	if m.cursor != 0 {
		t.Fatalf("expected cursor 0 after up arrow, got %d", m.cursor)
	}
}

func TestBackspaceRemovesRune(t *testing.T) {
	m := newTestModel()
	m.message = "AB"
	m, _ = send(m, backspaceMsg())
	if m.message != "A" {
		t.Fatalf("expected message 'A' after backspace, got %q", m.message)
	}
}

func TestGetConfig(t *testing.T) {
	m := newTestModel()
	m.message = "HELLO"
	m.authorName = "User"
	m.authorEmail = "u@x.com"
	m.username = "testuser"
	m.year = 2025
	m.align = "center"
	m.confirmed = true

	cfg := m.GetConfig()
	if cfg.Message != "HELLO" {
		t.Errorf("Message: got %q", cfg.Message)
	}
	if cfg.AuthorName != "User" {
		t.Errorf("AuthorName: got %q", cfg.AuthorName)
	}
	if cfg.AuthorEmail != "u@x.com" {
		t.Errorf("AuthorEmail: got %q", cfg.AuthorEmail)
	}
	if cfg.Username != "testuser" {
		t.Errorf("Username: got %q", cfg.Username)
	}
	if cfg.Year != 2025 {
		t.Errorf("Year: got %d", cfg.Year)
	}
	if cfg.Align != "center" {
		t.Errorf("Align: got %q", cfg.Align)
	}
	if !cfg.Confirmed {
		t.Error("expected Confirmed true")
	}
}

func TestViewRendersWithoutPanic(t *testing.T) {
	steps := []step{stepMessage, stepAuthorName, stepAuthorEmail, stepUsername, stepYear, stepAlign, stepPreview, stepConfirm}
	for _, s := range steps {
		m := newTestModel()
		m.step = s
		m.message = "HI"
		m.authorName = "User"
		m.authorEmail = "u@x.com"
		m.username = "testuser"
		out := m.View()
		if out == "" {
			t.Errorf("View() returned empty for step %d", s)
		}
	}
}
