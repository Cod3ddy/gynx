package prompter

import (
	"fmt"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/stretchr/testify/assert"
)

func resizePrompt(message string, width, height int) confirmModel {
	updated, _ := newConfirmModel(message).Update(tea.WindowSizeMsg{Width: width, Height: height})
	return updated.(confirmModel)
}

func promptMessage(command, body string) string {
	return fmt.Sprintf("gynx: %s\nwarning: Copy can overwrite existing files\n\n%s\n\nProceed?", command, body)
}

func manyFileCommand(count int) string {
	var command strings.Builder
	command.WriteString("cp")
	for i := range count {
		fmt.Fprintf(&command, " file_%04d.txt", i)
	}
	command.WriteString(" final_folder/")
	return command.String()
}

func TestConfirmModel_View_FitsTerminal(t *testing.T) {
	shortDiff := "--- b\n+++ a\n@@ -1 +1 @@\n-old\n+new"
	longDiff := "--- b\n+++ a\n" + strings.Repeat("+new line\n", 200)
	wideDiff := "--- b\n+++ a\n" + strings.Repeat("+"+strings.Repeat("x", 500)+"\n", 30)

	tabbedDiff := "--- b\n+++ a\n" + strings.Repeat(" \t\t\t"+strings.Repeat("x", 70)+"\n", 30)

	prompts := []struct {
		name    string
		message string
	}{
		{name: "no preview", message: "gynx: cp a b\nwarning: overwrite\nProceed?"},
		{name: "short diff", message: promptMessage("cp a b", shortDiff)},
		{name: "long diff", message: promptMessage("cp a b", longDiff)},
		{name: "wide diff", message: promptMessage("cp a b", wideDiff)},
		{name: "tabbed diff", message: promptMessage("cp a b", tabbedDiff)},
		{name: "many files", message: promptMessage(manyFileCommand(400), "")},
		{name: "many files with diff", message: promptMessage(manyFileCommand(400), longDiff)},
		{name: "one very long path", message: promptMessage("cp "+strings.Repeat("p", 3000)+" b", shortDiff)},
	}
	sizes := []struct{ width, height int }{
		{200, 50}, {100, 35}, {80, 24}, {80, 20}, {80, 15}, {60, 24}, {50, 18}, {44, 14},
	}

	for _, prompt := range prompts {
		for _, size := range sizes {
			t.Run(fmt.Sprintf("%s at %dx%d", prompt.name, size.width, size.height), func(t *testing.T) {
				view := resizePrompt(prompt.message, size.width, size.height).View()

				assert.LessOrEqual(t, lipgloss.Height(view), size.height)
				assert.LessOrEqual(t, lipgloss.Width(view), size.width)
				assert.Contains(t, view, "gynx: cp")
				assert.Contains(t, view, "warning:")
				assert.Contains(t, view, "Proceed?")
				assert.Contains(t, view, "y: proceed")
			})
		}
	}
}

func TestConfirmModel_LongCommandCanBeReadInFull(t *testing.T) {
	m := resizePrompt(promptMessage(manyFileCommand(100), ""), 80, 24)

	firstView := m.View()
	assert.Contains(t, firstView, "…")
	assert.Contains(t, firstView, "final_folder/")

	var seen strings.Builder
	for range 200 {
		seen.WriteString(m.View())
		updated, _ := m.Update(tea.KeyMsg{Type: tea.KeyDown})
		m = updated.(confirmModel)
	}

	var missing []string
	for i := range 100 {
		if name := fmt.Sprintf("file_%04d.txt", i); !strings.Contains(seen.String(), name) {
			missing = append(missing, name)
		}
	}
	assert.Empty(t, missing)
}

func TestConfirmModel_PreviewGrowsBackAfterResize(t *testing.T) {
	m := resizePrompt(promptMessage("cp a b", strings.Repeat("+line\n", 100)), 80, 16)
	assert.Less(t, m.viewport.Height, confirmViewportHeight)

	updated, _ := m.Update(tea.WindowSizeMsg{Width: 100, Height: 50})

	assert.Equal(t, confirmViewportHeight, updated.(confirmModel).viewport.Height)
}

func TestConfirmModel_View_FitsTerminalWhileScrolling(t *testing.T) {
	m := resizePrompt(promptMessage("cp a b", strings.Repeat("+line\n", 60)), 60, 14)

	for range 60 {
		assert.LessOrEqual(t, lipgloss.Height(m.View()), 14)
		assert.Contains(t, m.View(), "gynx: cp a b")

		updated, _ := m.Update(tea.KeyMsg{Type: tea.KeyDown})
		m = updated.(confirmModel)
	}
	assert.Contains(t, m.View(), "100%")
}
