package ui

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/key"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/lazycron/lazycron/internal/model"
	"github.com/lazycron/lazycron/internal/schedule"
)

// formField identifies which field in the job form has focus.
type formField int

const (
	fieldType formField = iota
	fieldSchedule
	fieldCommand
)

// JobFormSubmitMsg is sent when the user submits the job form.
type JobFormSubmitMsg struct {
	Job  model.Job
	Edit bool
}

// JobFormModel is the Bubble Tea model for the create/edit job dialog.
type JobFormModel struct {
	visible        bool
	editing        bool
	editJob        *model.Job
	field          formField
	jobType        int
	scheduleInput  string
	commandInput   string
	resolvedCron   string
	nextRuns       []time.Time
	parseError     error
	cmdError       string
	availableTypes []model.SourceType
	width          int
	height         int
}

// NewJobFormModel creates a new job form model with the available provider types.
func NewJobFormModel(types []model.SourceType) JobFormModel {
	return JobFormModel{
		availableTypes: types,
	}
}

// Show opens the form. If job is non-nil, pre-populates fields for editing.
func (m *JobFormModel) Show(job *model.Job) {
	m.visible = true
	m.field = fieldSchedule
	m.parseError = nil
	m.cmdError = ""
	m.resolvedCron = ""
	m.nextRuns = nil

	if job != nil {
		m.editing = true
		m.editJob = job
		m.scheduleInput = job.Schedule
		m.commandInput = job.Command
		// Find the index for this job's source type.
		m.jobType = 0
		for i, t := range m.availableTypes {
			if t == job.Source {
				m.jobType = i
				break
			}
		}
		// Resolve the schedule if pre-populated.
		m.resolveSchedule()
	} else {
		m.editing = false
		m.editJob = nil
		m.jobType = 0
		m.scheduleInput = ""
		m.commandInput = ""
	}
}

// Hide closes the form.
func (m *JobFormModel) Hide() {
	m.visible = false
}

// Visible returns whether the form is currently shown.
func (m *JobFormModel) Visible() bool {
	return m.visible
}

// SetSize updates the form dimensions.
func (m *JobFormModel) SetSize(width, height int) {
	m.width = width
	m.height = height
}

// Update handles key messages when the form is visible.
func (m JobFormModel) Update(msg tea.Msg) (JobFormModel, tea.Cmd) {
	if !m.visible {
		return m, nil
	}

	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch {
		case key.Matches(msg, Keys.Escape):
			m.visible = false
			return m, nil

		case msg.String() == "tab":
			// Cycle forward through fields.
			switch m.field {
			case fieldType:
				m.field = fieldSchedule
			case fieldSchedule:
				m.field = fieldCommand
			case fieldCommand:
				m.field = fieldType
			}
			return m, nil

		case msg.String() == "shift+tab":
			// Cycle backward through fields.
			switch m.field {
			case fieldType:
				m.field = fieldCommand
			case fieldSchedule:
				m.field = fieldType
			case fieldCommand:
				m.field = fieldSchedule
			}
			return m, nil

		case key.Matches(msg, Keys.Enter):
			if m.field == fieldCommand && m.parseError == nil && m.resolvedCron != "" && m.commandInput != "" {
				job := m.buildJob()
				return m, func() tea.Msg {
					return JobFormSubmitMsg{Job: job, Edit: m.editing}
				}
			}
			return m, nil

		case msg.String() == "left":
			if m.field == fieldType && len(m.availableTypes) > 0 {
				m.jobType--
				if m.jobType < 0 {
					m.jobType = len(m.availableTypes) - 1
				}
			}
			return m, nil

		case msg.String() == "right":
			if m.field == fieldType && len(m.availableTypes) > 0 {
				m.jobType++
				if m.jobType >= len(m.availableTypes) {
					m.jobType = 0
				}
			}
			return m, nil

		case msg.String() == "backspace":
			switch m.field {
			case fieldSchedule:
				if len(m.scheduleInput) > 0 {
					m.scheduleInput = m.scheduleInput[:len(m.scheduleInput)-1]
					m.resolveSchedule()
				}
			case fieldCommand:
				if len(m.commandInput) > 0 {
					m.commandInput = m.commandInput[:len(m.commandInput)-1]
					m.cmdError = validateCommand(m.commandInput)
				}
			}
			return m, nil

		default:
			// Append regular characters to the active text field.
			if len(msg.String()) == 1 || msg.String() == " " {
				r := msg.Runes
				if len(r) == 1 {
					switch m.field {
					case fieldSchedule:
						m.scheduleInput += string(r)
						m.resolveSchedule()
					case fieldCommand:
						m.commandInput += string(r)
						m.cmdError = validateCommand(m.commandInput)
					}
				}
			}
			return m, nil
		}
	}

	return m, nil
}

// View renders the job form dialog.
func (m JobFormModel) View() string {
	if !m.visible {
		return ""
	}

	var b strings.Builder

	// Title
	if m.editing {
		b.WriteString(TitleStyle.Render("Edit Job"))
	} else {
		b.WriteString(TitleStyle.Render("New Job"))
	}
	b.WriteString("\n\n")

	// Type selector
	b.WriteString(m.fieldLabel("Type", fieldType))
	b.WriteString("  ")
	for i, t := range m.availableTypes {
		name := t.String()
		if i == m.jobType {
			b.WriteString(SelectedStyle.Render("[" + name + "]"))
		} else {
			b.WriteString(DisabledStyle.Render(" " + name + " "))
		}
		if i < len(m.availableTypes)-1 {
			b.WriteString(" ")
		}
	}
	if m.field == fieldType {
		b.WriteString(DisabledStyle.Render("  <-/->"))
	}
	b.WriteString("\n\n")

	// Schedule input
	b.WriteString(m.fieldLabel("Schedule", fieldSchedule))
	b.WriteString("  ")
	if m.field == fieldSchedule {
		b.WriteString(m.scheduleInput)
		b.WriteString(SelectedStyle.Render("_"))
	} else {
		if m.scheduleInput == "" {
			b.WriteString(DisabledStyle.Render("e.g. every day at 2pm"))
		} else {
			b.WriteString(m.scheduleInput)
		}
	}
	b.WriteString("\n")

	// Resolved cron expression
	if m.resolvedCron != "" {
		b.WriteString("           ")
		b.WriteString(SubtitleStyle.Render("cron: " + m.resolvedCron))
		b.WriteString("\n")
	}

	// Next runs
	if len(m.nextRuns) > 0 {
		b.WriteString("           ")
		b.WriteString(SubtitleStyle.Render("next:"))
		b.WriteString("\n")
		for _, t := range m.nextRuns {
			b.WriteString("             ")
			b.WriteString(SubtitleStyle.Render(t.Format("Mon Jan 2 15:04")))
			b.WriteString("\n")
		}
	}

	// Parse error
	if m.parseError != nil && m.scheduleInput != "" {
		b.WriteString("           ")
		b.WriteString(ErrorStyle.Render(m.parseError.Error()))
		b.WriteString("\n")
	}

	b.WriteString("\n")

	// Command input
	b.WriteString(m.fieldLabel("Command", fieldCommand))
	b.WriteString("  ")
	if m.field == fieldCommand {
		b.WriteString(m.commandInput)
		b.WriteString(SelectedStyle.Render("_"))
	} else {
		if m.commandInput == "" {
			b.WriteString(DisabledStyle.Render("e.g. /usr/bin/backup.sh"))
		} else {
			b.WriteString(m.commandInput)
		}
	}
	b.WriteString("\n")

	if m.cmdError != "" {
		b.WriteString(fmt.Sprintf("           %s\n", ErrorStyle.Render("\u26a0 "+m.cmdError)))
	}

	b.WriteString("\n")

	// Help line
	canSubmit := m.parseError == nil && m.resolvedCron != "" && m.commandInput != ""
	var helpParts []string
	helpParts = append(helpParts, "tab:next field")
	if canSubmit {
		helpParts = append(helpParts, "enter:submit")
	}
	helpParts = append(helpParts, "esc:cancel")
	b.WriteString(HelpStyle.Render(strings.Join(helpParts, "  ")))

	// Wrap in a styled box.
	formWidth := m.width - 4
	if formWidth < 40 {
		formWidth = 40
	}

	formStyle := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color("62")).
		Padding(1, 2).
		Width(formWidth)

	return formStyle.Render(b.String())
}

// fieldLabel returns a styled label for a form field, highlighted if focused.
func (m JobFormModel) fieldLabel(name string, f formField) string {
	label := fmt.Sprintf("%-8s", name)
	if m.field == f {
		return TitleStyle.Render(label)
	}
	return SubtitleStyle.Render(label)
}

// resolveSchedule parses the schedule input and updates resolved cron / next runs.
func (m *JobFormModel) resolveSchedule() {
	if m.scheduleInput == "" {
		m.resolvedCron = ""
		m.nextRuns = nil
		m.parseError = nil
		return
	}

	cron, err := schedule.ParseToCron(m.scheduleInput)
	if err != nil {
		m.parseError = err
		m.resolvedCron = ""
		m.nextRuns = nil
		return
	}

	m.parseError = nil
	m.resolvedCron = cron

	runs, err := schedule.NextRunsFromCron(cron, time.Now(), 3)
	if err != nil {
		m.nextRuns = nil
		return
	}
	m.nextRuns = runs
}

// validateCommand checks if the command's executable exists on the system.
func validateCommand(cmd string) string {
	if cmd == "" {
		return ""
	}
	parts := strings.Fields(cmd)
	executable := parts[0]
	if filepath.IsAbs(executable) {
		info, err := os.Stat(executable)
		if err != nil {
			return fmt.Sprintf("not found: %s", executable)
		}
		if info.Mode()&0111 == 0 {
			return fmt.Sprintf("not executable: %s", executable)
		}
		return ""
	}
	if _, err := exec.LookPath(executable); err != nil {
		return fmt.Sprintf("not in PATH: %s", executable)
	}
	return ""
}

// buildJob constructs a model.Job from the form's current state.
func (m JobFormModel) buildJob() model.Job {
	job := model.Job{
		Schedule: m.resolvedCron,
		Command:  m.commandInput,
		Enabled:  true,
	}

	if len(m.availableTypes) > 0 {
		job.Source = m.availableTypes[m.jobType]
	}

	if m.editing && m.editJob != nil {
		job.ID = m.editJob.ID
		job.Name = m.editJob.Name
		job.User = m.editJob.User
	}

	return job
}
