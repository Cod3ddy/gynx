package prompter

import (
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func isQuitCmd(cmd tea.Cmd) bool {
	if cmd == nil {
		return false
	}
	_, ok := cmd().(tea.QuitMsg)
	return ok
}

func TestConfirmModel_YKeyConfirmsAndQuits(t *testing.T) {
	m := newConfirmModel("hello")

	updated, cmd := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("y")})
	cm := updated.(confirmModel)

	assert.True(t, cm.confirmed)
	require.True(t, isQuitCmd(cmd))
}

func TestConfirmModel_EnterKeyAbortsAndQuits(t *testing.T) {
	m := newConfirmModel("hello")

	updated, cmd := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	cm := updated.(confirmModel)

	assert.False(t, cm.confirmed)
	require.True(t, isQuitCmd(cmd))
}

func TestConfirmModel_View_HintMatchesKeys(t *testing.T) {
	view := newConfirmModel("gynx: danger\nwarning: be careful\nProceed?").View()

	assert.Contains(t, view, "y: proceed")
	assert.Contains(t, view, "n/enter/esc/ctrl+c: abort")
}

func TestConfirmModel_NKeyAbortsAndQuits(t *testing.T) {
	m := newConfirmModel("hello")

	updated, cmd := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("n")})
	cm := updated.(confirmModel)

	assert.False(t, cm.confirmed)
	require.True(t, isQuitCmd(cmd))
}

func TestConfirmModel_EscKeyAbortsAndQuits(t *testing.T) {
	m := newConfirmModel("hello")

	updated, cmd := m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	cm := updated.(confirmModel)

	assert.False(t, cm.confirmed)
	require.True(t, isQuitCmd(cmd))
}

func TestConfirmModel_CtrlCAbortsAndQuits(t *testing.T) {
	m := newConfirmModel("hello")

	updated, cmd := m.Update(tea.KeyMsg{Type: tea.KeyCtrlC})
	cm := updated.(confirmModel)

	assert.False(t, cm.confirmed)
	require.True(t, isQuitCmd(cmd))
}

func TestConfirmModel_UnrecognizedKeyDoesNotQuit(t *testing.T) {
	m := newConfirmModel("hello")

	updated, cmd := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("x")})
	cm := updated.(confirmModel)

	assert.False(t, cm.confirmed)
	assert.False(t, isQuitCmd(cmd))
}

func TestConfirmModel_WindowSizeMsgCapsBoxWidthAndCentersOnLargeTerminal(t *testing.T) {
	m := newConfirmModel("hello")

	updated, _ := m.Update(tea.WindowSizeMsg{Width: 200, Height: 50})
	cm := updated.(confirmModel)

	assert.Equal(t, confirmMaxBoxWidth-boxChromeWidth, cm.viewport.Width)
	assert.Equal(t, confirmViewportHeight, cm.viewport.Height)
}

func TestConfirmModel_SmallWindowShrinksBoxAndClampsMinimums(t *testing.T) {
	m := newConfirmModel("gynx: cp a b\nwarning: Copy can overwrite existing files\n\n-old\n+new\n\nProceed?")

	updated, _ := m.Update(tea.WindowSizeMsg{Width: 40, Height: 10})
	cm := updated.(confirmModel)

	// avail (36) is below confirmMinBoxWidth, so it clamps up to the minimum.....
	assert.Equal(t, confirmMinBoxWidth-boxChromeWidth, cm.viewport.Width)

	assert.Equal(t, confirmMinViewportHeight, cm.viewport.Height)
}

func TestSplitPrompt_SeparatesHeaderBodyAndFooter(t *testing.T) {
	message := "gynx: cp src dest\nwarning: Copy can overwrite existing files\n\n--- dest\n+++ src\n@@ -1 +1 @@\n-old\n+new\n\nProceed?"

	header, body, footer := splitPrompt(message)

	assert.Equal(t, "gynx: cp src dest\nwarning: Copy can overwrite existing files", header)
	assert.Equal(t, "--- dest\n+++ src\n@@ -1 +1 @@\n-old\n+new", body)
	assert.Equal(t, "Proceed?", footer)
}

func TestSplitPrompt_NoBodyWhenNotApplicable(t *testing.T) {
	message := "gynx: danger\nwarning: be careful\nProceed?"

	header, body, footer := splitPrompt(message)

	assert.Equal(t, "gynx: danger\nwarning: be careful", header)
	assert.Equal(t, "", body)
	assert.Equal(t, "Proceed?", footer)
}

func TestConfirmModel_View_OmitsBoxWhenBodyEmpty(t *testing.T) {
	m := newConfirmModel("gynx: danger\nwarning: be careful\nProceed?")

	view := m.View()

	assert.NotContains(t, view, "╭")
}

func TestConfirmModel_View_RendersBoxWhenBodyPresent(t *testing.T) {
	m := newConfirmModel("gynx: cp a b\nwarning: overwrite\n\n--- b\n+++ a\n@@ -1 +1 @@\n-old\n+new\n\nProceed?")

	view := m.View()

	assert.Contains(t, view, "╭")
}
