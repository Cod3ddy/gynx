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
	confirmChromeLines       = 10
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
}

func newConfirmModel(message string) confirmModel {
	header, body, footer := splitPrompt(message)

	vp := viewport.New(confirmMaxBoxWidth-boxChromeWidth, confirmViewportHeight)
	vp.SetContent(colorizeBody(body))

	return confirmModel{header: header, body: body, footer: footer, viewport: vp}
}

func (m confirmModel) Init() tea.Cmd { return nil }

func (m confirmModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.termWidth, m.termHeight = msg.Width, msg.Height

		boxWidth := confirmMaxBoxWidth
		if avail := msg.Width - 4; avail < boxWidth {
			boxWidth = avail
		}
		if boxWidth < confirmMinBoxWidth {
			boxWidth = confirmMinBoxWidth
		}
		m.viewport.Width = boxWidth - boxChromeWidth

		switch h := msg.Height - confirmChromeLines; {
		case h < confirmMinViewportHeight:
			m.viewport.Height = confirmMinViewportHeight
		case h < confirmViewportHeight:
			m.viewport.Height = h
		}
		return m, nil
	case tea.KeyMsg:
		switch msg.String() {
		case "y", "Y", "enter":
			m.confirmed, m.quitting = true, true
			return m, tea.Quit
		case "n", "N", "esc", "ctrl+c":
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

func (m confirmModel) View() string {
	boxWidth := m.viewport.Width + boxChromeWidth
	centered := lipgloss.NewStyle().Width(boxWidth).Align(lipgloss.Center)

	parts := []string{centered.Render(colorizeHeader(m.header))}

	if strings.TrimSpace(m.body) != "" {
		parts = append(parts, boxStyle.Width(m.viewport.Width).Render(m.viewport.View()))
	}

	parts = append(parts, centered.Render(proceedStyle.Render(m.footer)))

	hint := "y/enter: proceed   n/esc/ctrl+c: abort   ↑/↓: scroll"
	if m.viewport.TotalLineCount() > m.viewport.Height {
		hint = fmt.Sprintf("%s   (%.0f%%)", hint, m.viewport.ScrollPercent()*100)
	}
	parts = append(parts, centered.Render(hintStyle.Render(hint)))

	content := strings.Join(parts, "\n\n")

	if m.termWidth > 0 && m.termHeight > 0 {
		return lipgloss.Place(m.termWidth, m.termHeight, lipgloss.Center, lipgloss.Center, content)
	}
	return content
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
