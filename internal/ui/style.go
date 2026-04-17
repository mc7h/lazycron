package ui

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
)

var (
	FocusedBorder  = lipgloss.NewStyle().BorderStyle(lipgloss.RoundedBorder()).BorderForeground(lipgloss.Color("255"))
	BlurredBorder  = lipgloss.NewStyle().BorderStyle(lipgloss.RoundedBorder()).BorderForeground(lipgloss.Color("240"))
	TitleStyle     = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("255"))
	SubtitleStyle  = lipgloss.NewStyle().Foreground(lipgloss.Color("240"))
	SelectedStyle  = lipgloss.NewStyle().Foreground(lipgloss.Color("229"))
	SuccessStyle   = lipgloss.NewStyle().Foreground(lipgloss.Color("42"))
	ErrorStyle     = lipgloss.NewStyle().Foreground(lipgloss.Color("196"))
	DisabledStyle  = lipgloss.NewStyle().Foreground(lipgloss.Color("240"))
	HelpStyle      = lipgloss.NewStyle().Foreground(lipgloss.Color("240"))
	SourceTagCron  = lipgloss.NewStyle().Foreground(lipgloss.Color("240"))
	SourceTagSys   = lipgloss.NewStyle().Foreground(lipgloss.Color("140"))
	SourceTagLaunchd = lipgloss.NewStyle().Foreground(lipgloss.Color("178"))
)

func RenderPanelWithTitle(title string, content string, width, height int, focused bool) string {
	borderColor := lipgloss.Color("240")
	if focused {
		borderColor = lipgloss.Color("255")
	}
	borderStyle := lipgloss.NewStyle().Foreground(borderColor)

	innerWidth := width - 2
	if innerWidth < 0 {
		innerWidth = 0
	}
	innerHeight := height - 2
	if innerHeight < 0 {
		innerHeight = 0
	}

	// Build top border with inline title: ╭─ Title ───...───╮
	titleText := TitleStyle.Render(title)
	titleLen := lipgloss.Width(titleText)
	topFill := innerWidth - titleLen - 2 // 2 for "─ " before title and " " after
	if topFill < 0 {
		topFill = 0
	}
	topLine := borderStyle.Render("╭─") + titleText + borderStyle.Render("─"+strings.Repeat("─", topFill)+"╮")

	// Bottom border
	bottomLine := borderStyle.Render("╰" + strings.Repeat("─", innerWidth) + "╯")

	// Pad/truncate content to fill the inner area
	contentStyle := lipgloss.NewStyle().Width(innerWidth).Height(innerHeight)
	paddedContent := contentStyle.Render(content)

	// Add side borders to each content line
	contentLines := strings.Split(paddedContent, "\n")
	left := borderStyle.Render("│")
	right := borderStyle.Render("│")
	var body strings.Builder
	for i, line := range contentLines {
		if i >= innerHeight {
			break
		}
		body.WriteString(left + line + right + "\n")
	}
	// Fill remaining lines if content is shorter
	emptyLine := left + strings.Repeat(" ", innerWidth) + right
	for i := len(contentLines); i < innerHeight; i++ {
		body.WriteString(emptyLine + "\n")
	}

	return topLine + "\n" + body.String() + bottomLine
}
