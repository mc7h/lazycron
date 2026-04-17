package ui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/bubbles/key"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// RunFinishedMsg is sent when a run-now command completes.
type RunFinishedMsg struct {
	JobID    string
	Output   string
	ExitCode int
}

// OverlayModel is the Bubble Tea model for the scrollable output overlay.
type OverlayModel struct {
	visible  bool
	title    string
	content  string
	exitCode int
	scroll   int
	width    int
	height   int
}

// NewOverlayModel creates a new overlay model.
func NewOverlayModel() OverlayModel {
	return OverlayModel{}
}

// Init satisfies the tea.Model interface.
func (m OverlayModel) Init() tea.Cmd {
	return nil
}

// Update handles key messages when the overlay is visible.
func (m OverlayModel) Update(msg tea.Msg) (OverlayModel, tea.Cmd) {
	if !m.visible {
		return m, nil
	}

	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch {
		case key.Matches(msg, Keys.Escape):
			m.visible = false
			m.scroll = 0
		case key.Matches(msg, Keys.Down):
			lines := m.contentLines()
			maxScroll := lines - m.visibleLines()
			if maxScroll < 0 {
				maxScroll = 0
			}
			if m.scroll < maxScroll {
				m.scroll++
			}
		case key.Matches(msg, Keys.Up):
			if m.scroll > 0 {
				m.scroll--
			}
		}
	}

	return m, nil
}

// Show makes the overlay visible with the given title.
func (m *OverlayModel) Show(title string) {
	m.visible = true
	m.title = title
	m.content = ""
	m.exitCode = 0
	m.scroll = 0
}

// SetResult sets the output content and exit code.
func (m *OverlayModel) SetResult(output string, exitCode int) {
	m.content = output
	m.exitCode = exitCode
}

// Visible returns whether the overlay is currently shown.
func (m *OverlayModel) Visible() bool {
	return m.visible
}

// SetSize updates the overlay dimensions.
func (m *OverlayModel) SetSize(width, height int) {
	m.width = width
	m.height = height
}

// View renders the overlay panel.
func (m OverlayModel) View() string {
	if !m.visible {
		return ""
	}

	var b strings.Builder

	// Title bar
	titleLine := TitleStyle.Render(m.title)

	// Exit code indicator
	var exitStr string
	if m.content != "" {
		if m.exitCode == 0 {
			exitStr = SuccessStyle.Render(" exit: 0")
		} else {
			exitStr = ErrorStyle.Render(fmt.Sprintf(" exit: %d", m.exitCode))
		}
	} else {
		exitStr = DisabledStyle.Render(" running...")
	}

	b.WriteString(titleLine + exitStr)
	b.WriteString("\n")
	b.WriteString(strings.Repeat("─", m.width))
	b.WriteString("\n")

	// Content area
	lines := strings.Split(m.content, "\n")
	visibleLines := m.visibleLines()
	if visibleLines <= 0 {
		visibleLines = len(lines)
	}

	end := m.scroll + visibleLines
	if end > len(lines) {
		end = len(lines)
	}

	start := m.scroll
	if start > len(lines) {
		start = len(lines)
	}

	for i := start; i < end; i++ {
		b.WriteString(lines[i])
		if i < end-1 {
			b.WriteString("\n")
		}
	}

	b.WriteString("\n")
	b.WriteString(strings.Repeat("─", m.width))
	b.WriteString("\n")
	b.WriteString(HelpStyle.Render("esc close  j/k scroll"))

	// Wrap in a styled box
	overlayStyle := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color("62")).
		Padding(0, 1).
		Width(m.width)

	return overlayStyle.Render(b.String())
}

// contentLines returns the number of lines in the content.
func (m OverlayModel) contentLines() int {
	if m.content == "" {
		return 0
	}
	return strings.Count(m.content, "\n") + 1
}

// visibleLines returns how many content lines fit in the overlay.
// Reserves space for title (1), separator (1), bottom separator (1), help (1).
func (m OverlayModel) visibleLines() int {
	lines := m.height - 4
	if lines < 1 {
		lines = 1
	}
	return lines
}
