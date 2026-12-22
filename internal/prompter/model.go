package prompter

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

const (
	confirmViewportHeight    = 15 // default visible diff lines before scrolling
	confirmMinViewportHeight = 3
	confirmMaxBoxWidth       = 96
	confirmMinBoxWidth       = 40
	boxChromeWidth           = 6
	boxBorderWidth           = 2
	longCommandBoxWidths     = 2
)

var (
	titleStyle   = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("39"))
	warningStyle = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("214"))
	addStyle     = lipgloss.NewStyle().Foreground(lipgloss.Color("42"))
	removeStyle  = lipgloss.NewStyle().Foreground(lipgloss.Color("203"))
	hunkStyle    = lipgloss.NewStyle().Foreground(lipgloss.Color("38"))
	fileStyle    = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("250"))
	proceedStyle = lipgloss.NewStyle().Bold(true)
	hintStyle    = lipgloss.NewStyle().Faint(true)
	boxStyle     = lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).BorderForeground(lipgloss.Color("240")).Padding(1, 2)
)

type confirmModel struct {
	header     string
	body       string
	footer     string
	viewport   viewport.Model
	termWidth  int
	termHeight int
	confirmed  bool
	quitting   bool
	compact    bool
}

func newConfirmModel(message string) confirmModel {
	header, body, footer := splitPrompt(message)

	m := confirmModel{
		header:   header,
		body:     strings.ReplaceAll(body, "\t", "    "),
		footer:   footer,
		viewport: viewport.New(confirmMaxBoxWidth-boxChromeWidth, confirmViewportHeight),
	}
	m.viewport.SetContent(m.previewContent())
	return m
}

func (m confirmModel) Init() tea.Cmd { return nil }

func (m confirmModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		return m.resized(msg.Width, msg.Height), nil
	case tea.KeyMsg:
		switch msg.String() {
		case "y", "Y":
			m.confirmed, m.quitting = true, true
			return m, tea.Quit
		case "n", "N", "enter", "esc", "ctrl+c":
			m.confirmed, m.quitting = false, true
			return m, tea.Quit
		default:
			var cmd tea.Cmd
			m.viewport, cmd = m.viewport.Update(msg)
			return m, cmd
		}
	}
	return m, nil
}

func (m confirmModel) resized(termWidth, termHeight int) confirmModel {
	m.termWidth, m.termHeight = termWidth, termHeight

	boxWidth := max(confirmMinBoxWidth, min(confirmMaxBoxWidth, termWidth-4))
	m.viewport.Width = boxWidth - boxChromeWidth
	m.viewport.SetContent(m.previewContent())

	m.compact = false
	availableHeight := m.availablePreviewHeight()
	if availableHeight < confirmMinViewportHeight {
		m.compact = true
		availableHeight = m.availablePreviewHeight()
	}

	m.viewport.Height = max(confirmMinViewportHeight, min(confirmViewportHeight, availableHeight))
	return m
}

func (m confirmModel) availablePreviewHeight() int {
	m.viewport.Height = confirmMinViewportHeight
	m.viewport.GotoBottom()
	heightAroundPreview := lipgloss.Height(m.promptContent()) - m.viewport.Height
	return m.termHeight - heightAroundPreview
}

func (m confirmModel) View() string {
	content := m.promptContent()

	if m.termWidth > 0 && m.termHeight > 0 {
		return lipgloss.Place(m.termWidth, m.termHeight, lipgloss.Center, lipgloss.Center, content)
	}
	return content
}

func (m confirmModel) promptContent() string {
	centered := lipgloss.NewStyle().Width(m.boxWidth()).Align(lipgloss.Center)
	box := boxStyle.Width(m.boxWidth() - boxBorderWidth)
	separator := "\n\n"
	if m.compact {
		box = box.Padding(0, 2)
		separator = "\n"
	}

	parts := []string{centered.Render(colorizeHeader(m.shortHeader()))}

	if m.hasPreview() {
		parts = append(parts, box.Render(m.viewport.View()))
	}

	parts = append(parts, centered.Render(proceedStyle.Render(m.footer)))

	hint := "y: proceed   n/enter/esc/ctrl+c: abort   ↑/↓: scroll"
	if m.viewport.TotalLineCount() > m.viewport.Height {
		hint = fmt.Sprintf("%s   (%.0f%%)", hint, m.viewport.ScrollPercent()*100)
	}
	parts = append(parts, centered.Render(hintStyle.Render(hint)))

	return strings.Join(parts, separator)
}

func (m confirmModel) boxWidth() int {
	return m.viewport.Width + boxChromeWidth
}

func (m confirmModel) hasPreview() bool {
	return m.isLongCommand() || strings.TrimSpace(m.body) != ""
}

func (m confirmModel) previewContent() string {
	body := colorizeBody(m.body)
	if !m.isLongCommand() {
		return body
	}

	command := lipgloss.NewStyle().Width(m.viewport.Width).Render(m.commandLine())
	return strings.TrimRight(command+"\n\n"+body, "\n")
}

func (m confirmModel) commandLine() string {
	command, _, _ := strings.Cut(m.header, "\n")
	return command
}

func (m confirmModel) isLongCommand() bool {
	return lipgloss.Width(m.commandLine()) > m.longCommandWidth()
}

func (m confirmModel) longCommandWidth() int {
	return longCommandBoxWidths * m.boxWidth()
}

func (m confirmModel) shortHeader() string {
	if !m.isLongCommand() {
		return m.header
	}

	command := m.commandLine()
	letters := []rune(command)
	keptAtEachEnd := min(len(letters), m.longCommandWidth()) / 3
	shortened := string(letters[:keptAtEachEnd]) + " … " + string(letters[len(letters)-keptAtEachEnd:])
	return shortened + strings.TrimPrefix(m.header, command)
}

func splitPrompt(message string) (header, body, footer string) {
	lines := strings.Split(message, "\n")

	end := len(lines)
	for end > 0 && strings.TrimSpace(lines[end-1]) == "" {
		end--
	}

	if end > 0 {
		footer = lines[end-1]
		lines = lines[:end-1]
	}

	i := 0
	var headerLines []string
	for i < len(lines) && (strings.HasPrefix(lines[i], "gynx:") || strings.HasPrefix(lines[i], "warning:")) {
		headerLines = append(headerLines, lines[i])
		i++
	}
	header = strings.Join(headerLines, "\n")

	rest := lines[i:]
	start, restEnd := 0, len(rest)
	for start < restEnd && strings.TrimSpace(rest[start]) == "" {
		start++
	}
	for restEnd > start && strings.TrimSpace(rest[restEnd-1]) == "" {
		restEnd--
	}
	body = strings.Join(rest[start:restEnd], "\n")

	return header, body, footer
}

func colorizeHeader(header string) string {
	lines := strings.Split(header, "\n")
	for i, line := range lines {
		switch {
		case strings.HasPrefix(line, "gynx:"):
			lines[i] = titleStyle.Render(line)
		case strings.HasPrefix(line, "warning:"):
			lines[i] = warningStyle.Render(line)
		}
	}
	return strings.Join(lines, "\n")
}

func colorizeBody(body string) string {
	if body == "" {
		return ""
	}
	lines := strings.Split(body, "\n")
	for i, line := range lines {
		switch {
		case strings.HasPrefix(line, "+++"), strings.HasPrefix(line, "---"):
			lines[i] = fileStyle.Render(line)
		case strings.HasPrefix(line, "@@"):
			lines[i] = hunkStyle.Render(line)
		case strings.HasPrefix(line, "+"):
			lines[i] = addStyle.Render(line)
		case strings.HasPrefix(line, "-"):
			lines[i] = removeStyle.Render(line)
		}
	}
	return strings.Join(lines, "\n")
}
