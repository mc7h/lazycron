package ui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/bubbles/key"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/lazycron/lazycron/internal/model"
)

// FilterMode controls which jobs are visible in the list.
type FilterMode int

const (
	FilterAll FilterMode = iota
	FilterCron
	FilterSystemd
	FilterLaunchd
)

// JobListModel is the Bubble Tea model for the job list panel.
type JobListModel struct {
	jobs      []model.Job
	filtered  []model.Job
	cursor    int
	filter    FilterMode
	width     int
	height    int
	focused   bool
	providers []model.SourceType
}

// NewJobListModel creates a new job list model for the given providers.
func NewJobListModel(providers []model.SourceType) JobListModel {
	return JobListModel{
		filter:    FilterAll,
		providers: providers,
	}
}

// Init satisfies the tea.Model interface.
func (m JobListModel) Init() tea.Cmd {
	return nil
}

// Update handles key messages when the job list panel is focused.
func (m JobListModel) Update(msg tea.Msg) (JobListModel, tea.Cmd) {
	if !m.focused {
		return m, nil
	}

	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch {
		case key.Matches(msg, Keys.Down):
			if m.cursor < len(m.filtered)-1 {
				m.cursor++
			}
		case key.Matches(msg, Keys.Up):
			if m.cursor > 0 {
				m.cursor--
			}
		case msg.String() == "a":
			m.filter = FilterAll
			m.applyFilter()
		case msg.String() == "c":
			if m.hasProvider(model.SourceCron) {
				m.filter = FilterCron
				m.applyFilter()
			}
		case msg.String() == "s":
			if m.hasProvider(model.SourceSystemd) {
				m.filter = FilterSystemd
				m.applyFilter()
			}
		case msg.String() == "l":
			if m.hasProvider(model.SourceLaunchd) {
				m.filter = FilterLaunchd
				m.applyFilter()
			}
		}
	}

	return m, nil
}

// View renders the job list panel.
func (m JobListModel) View() string {
	var b strings.Builder

	// Filter bar
	b.WriteString(m.renderFilterBar())
	b.WriteString("\n")

	if len(m.filtered) == 0 {
		return DisabledStyle.Render("  No scheduled jobs.\n  Press n to create one.")
	}

	// Calculate visible area: total height minus filter bar (1) + trailing newline
	visibleRows := m.height - 2
	if visibleRows < 1 {
		visibleRows = len(m.filtered)
	}

	// Determine scroll window to keep cursor visible
	scrollOffset := 0
	if m.cursor >= visibleRows {
		scrollOffset = m.cursor - visibleRows + 1
	}

	end := scrollOffset + visibleRows
	if end > len(m.filtered) {
		end = len(m.filtered)
	}

	for i := scrollOffset; i < end; i++ {
		job := m.filtered[i]
		line := m.renderJobLine(job, i == m.cursor)
		b.WriteString(line)
		if i < end-1 {
			b.WriteString("\n")
		}
	}

	return b.String()
}

// renderJobLine renders a single job entry in the list.
func (m JobListModel) renderJobLine(job model.Job, selected bool) string {
	// Status indicator
	var indicator string
	if !job.Enabled {
		indicator = DisabledStyle.Render("○")
	} else {
		indicator = SuccessStyle.Render("●")
	}

	// Job name
	name := job.Name
	if name == "" {
		name = job.ID
	}

	// Truncate name to fit width (leave room for indicator + space + tag)
	maxNameLen := m.width - 12
	if maxNameLen < 10 {
		maxNameLen = 10
	}
	if len(name) > maxNameLen {
		name = name[:maxNameLen-1] + "…"
	}

	// Source tag
	tag := m.renderSourceTag(job.Source)

	line := fmt.Sprintf(" %s %s %s", indicator, name, tag)

	if selected {
		style := SelectedStyle.Background(lipgloss.Color("62")).Foreground(lipgloss.Color("229"))
		return style.Render(line)
	}
	return line
}

// renderSourceTag renders a colored source type badge.
func (m JobListModel) renderSourceTag(source model.SourceType) string {
	switch source {
	case model.SourceCron:
		return SourceTagCron.Render("[cron]")
	case model.SourceSystemd:
		return SourceTagSys.Render("[sys]")
	case model.SourceLaunchd:
		return SourceTagLaunchd.Render("[launchd]")
	default:
		return DisabledStyle.Render("[?]")
	}
}

// renderFilterBar renders the filter key hints showing only available providers.
func (m JobListModel) renderFilterBar() string {
	var parts []string

	render := func(label string, active bool) string {
		if active {
			return TitleStyle.Render(label)
		}
		return HelpStyle.Render(label)
	}

	parts = append(parts, render("[a]ll", m.filter == FilterAll))

	for _, p := range m.providers {
		switch p {
		case model.SourceCron:
			parts = append(parts, render("[c]ron", m.filter == FilterCron))
		case model.SourceSystemd:
			parts = append(parts, render("[s]ystemd", m.filter == FilterSystemd))
		case model.SourceLaunchd:
			parts = append(parts, render("[l]aunchd", m.filter == FilterLaunchd))
		}
	}

	return " " + strings.Join(parts, " ")
}

// SetJobs replaces the job list and re-applies the current filter.
func (m *JobListModel) SetJobs(jobs []model.Job) {
	m.jobs = jobs
	m.applyFilter()
}

// SetSize updates the panel dimensions.
func (m *JobListModel) SetSize(width, height int) {
	m.width = width
	m.height = height
}

// SetFocused sets whether this panel has keyboard focus.
func (m *JobListModel) SetFocused(focused bool) {
	m.focused = focused
}

// SelectedJob returns the currently selected job, or nil if none.
func (m *JobListModel) SelectedJob() *model.Job {
	if m.cursor < 0 || m.cursor >= len(m.filtered) {
		return nil
	}
	job := m.filtered[m.cursor]
	return &job
}

// applyFilter rebuilds the filtered list from the full job list.
func (m *JobListModel) applyFilter() {
	m.filtered = nil
	for _, j := range m.jobs {
		switch m.filter {
		case FilterAll:
			m.filtered = append(m.filtered, j)
		case FilterCron:
			if j.Source == model.SourceCron {
				m.filtered = append(m.filtered, j)
			}
		case FilterSystemd:
			if j.Source == model.SourceSystemd {
				m.filtered = append(m.filtered, j)
			}
		case FilterLaunchd:
			if j.Source == model.SourceLaunchd {
				m.filtered = append(m.filtered, j)
			}
		}
	}

	// Clamp cursor
	if m.cursor >= len(m.filtered) {
		m.cursor = len(m.filtered) - 1
	}
	if m.cursor < 0 {
		m.cursor = 0
	}
}

// hasProvider checks if a source type is in the available providers.
func (m *JobListModel) hasProvider(source model.SourceType) bool {
	for _, p := range m.providers {
		if p == source {
			return true
		}
	}
	return false
}
