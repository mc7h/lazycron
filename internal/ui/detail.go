package ui

import (
	"fmt"
	"strings"
	"time"

	"github.com/lazycron/lazycron/internal/model"
)

// DetailModel is the Bubble Tea model for the job detail panel.
type DetailModel struct {
	job    *model.Job
	width  int
	height int
}

// NewDetailModel creates a new detail panel model.
func NewDetailModel() DetailModel {
	return DetailModel{}
}

// SetJob sets the job to display in the detail panel.
func (m *DetailModel) SetJob(job *model.Job) {
	m.job = job
}

// SetSize updates the panel dimensions.
func (m *DetailModel) SetSize(width, height int) {
	m.width = width
	m.height = height
}

// View renders the detail panel.
func (m DetailModel) View() string {
	if m.job == nil {
		return DisabledStyle.Render("  No job selected")
	}

	var b strings.Builder

	// Source
	b.WriteString(m.renderField("Source", m.job.Source.String()))

	// Schedule
	b.WriteString(m.renderField("Schedule", m.job.Schedule))

	// Command
	cmd := m.job.Command
	maxCmdLen := m.width - 12
	if maxCmdLen > 0 && len(cmd) > maxCmdLen {
		cmd = cmd[:maxCmdLen-1] + "…"
	}
	b.WriteString(m.renderField("Command", cmd))

	// Next run
	nextRunStr := "N/A"
	if !m.job.NextRun.IsZero() {
		dur := time.Until(m.job.NextRun)
		if dur < 0 {
			nextRunStr = "overdue"
		} else {
			nextRunStr = formatDuration(dur)
		}
	}
	b.WriteString(m.renderField("Next run", nextRunStr))

	// Enabled status
	var enabledStr string
	if m.job.Enabled {
		enabledStr = SuccessStyle.Render("enabled")
	} else {
		enabledStr = ErrorStyle.Render("disabled")
	}
	b.WriteString(fmt.Sprintf("  %s  %s", SubtitleStyle.Render("Status"), enabledStr))

	return b.String()
}

// renderField renders a label-value pair.
func (m DetailModel) renderField(label, value string) string {
	return fmt.Sprintf("  %s  %s\n", SubtitleStyle.Render(label), value)
}

// formatDuration formats a duration as a human-readable relative time string
// like "2h 14m" or "3d 1h".
func formatDuration(d time.Duration) string {
	if d < 0 {
		d = -d
	}

	days := int(d.Hours()) / 24
	hours := int(d.Hours()) % 24
	minutes := int(d.Minutes()) % 60

	switch {
	case days > 0:
		if hours > 0 {
			return fmt.Sprintf("%dd %dh", days, hours)
		}
		return fmt.Sprintf("%dd", days)
	case hours > 0:
		if minutes > 0 {
			return fmt.Sprintf("%dh %dm", hours, minutes)
		}
		return fmt.Sprintf("%dh", hours)
	case minutes > 0:
		return fmt.Sprintf("%dm", minutes)
	default:
		return "<1m"
	}
}
