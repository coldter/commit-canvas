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

// send dispatches a message to the model and returns the updated model.
func send(m model, msg tea.Msg) (model, tea.Cmd) {
	result, cmd := m.Update(msg)
	// handleEnter uses pointer receiver, so result can be *model or model
	switch v := result.(type) {
	case model:
		return v, cmd
	case *model:
		return *v, cmd
	default:
		panic(fmt.Sprintf("unexpected model type: %T", result))
	}
}

func TestStepTransitions_HappyPath(t *testing.T) {
	m := newModel()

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
	if m.step != stepYear {
		t.Fatalf("expected stepYear, got %d", m.step)
	}

	// Step 4: leave year empty (rolling window)
	m, _ = send(m, enterMsg())
	if m.step != stepAlign {
		t.Fatalf("expected stepAlign, got %d", m.step)
	}
	if m.year != 0 {
		t.Fatalf("expected year 0 (rolling), got %d", m.year)
	}

	// Step 5: accept default alignment
	m, _ = send(m, enterMsg())
	if m.step != stepPreview {
		t.Fatalf("expected stepPreview, got %d", m.step)
	}

	// Step 6: preview -> confirm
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

func TestEmptyMessageRejected(t *testing.T) {
	m := newModel()
	m, _ = send(m, enterMsg())
	if m.step != stepMessage {
		t.Fatal("expected to stay on stepMessage with empty input")
	}
	if m.err == nil {
		t.Fatal("expected error for empty message")
	}
}

func TestEmptyAuthorNameRejected(t *testing.T) {
	m := newModel()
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

func TestEmptyAuthorEmailRejected(t *testing.T) {
	m := newModel()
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
	m := newModel()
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

	// Enter should parse year
	m, _ = send(m, enterMsg())
	if m.year != 2025 {
		t.Fatalf("expected year 2025, got %d", m.year)
	}
}

func TestEscGoesBack(t *testing.T) {
	m := newModel()
	m.message = "HI"
	m.step = stepAuthorName
	m, _ = send(m, escMsg())
	if m.step != stepMessage {
		t.Fatalf("expected Esc to go back to stepMessage, got %d", m.step)
	}
}

func TestCtrlCQuits(t *testing.T) {
	m := newModel()
	m, cmd := send(m, ctrlCMsg())
	if !m.quitting {
		t.Fatal("expected quitting to be true")
	}
	if cmd == nil {
		t.Fatal("expected Quit command")
	}
}

func TestQTypesInMessageStep(t *testing.T) {
	m := newModel()
	m, _ = send(m, keyMsg("q"))
	if m.message != "q" {
		t.Fatalf("expected message 'q', got %q", m.message)
	}
	if m.quitting {
		t.Fatal("q should not quit during message step")
	}
}

func TestTabCyclesAlignment(t *testing.T) {
	m := newModel()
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

func TestBackspaceRemovesRune(t *testing.T) {
	m := newModel()
	m.message = "AB"
	m, _ = send(m, backspaceMsg())
	if m.message != "A" {
		t.Fatalf("expected message 'A' after backspace, got %q", m.message)
	}
}

func TestGetConfig(t *testing.T) {
	m := newModel()
	m.message = "HELLO"
	m.authorName = "User"
	m.authorEmail = "u@x.com"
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
	// Verify View() doesn't panic for any step
	steps := []step{stepMessage, stepAuthorName, stepAuthorEmail, stepYear, stepAlign, stepPreview, stepConfirm}
	for _, s := range steps {
		m := newModel()
		m.step = s
		m.message = "HI"
		m.authorName = "User"
		m.authorEmail = "u@x.com"
		out := m.View()
		if out == "" {
			t.Errorf("View() returned empty for step %d", s)
		}
	}
}
