package ui

import (
	"fmt"
	"os/exec"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/key"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/lazycron/lazycron/internal/model"
	"github.com/lazycron/lazycron/internal/service"
)

// panel identifies which panel has focus.
type panel int

const (
	panelJobs panel = iota
	panelDetail
	panelHistory
)

// tickMsg fires on the periodic refresh timer.
type tickMsg time.Time

// jobsLoadedMsg is sent when background job loading completes.
type jobsLoadedMsg struct {
	jobs []model.Job
}

// historyLoadedMsg is sent when background history loading completes.
type historyLoadedMsg struct {
	jobID      string
	executions []model.Execution
}

// deleteFinishedMsg is sent when a delete operation completes.
type deleteFinishedMsg struct {
	err error
}

// AppModel is the top-level Bubble Tea model that wires all panels together.
type AppModel struct {
	svc           *service.Service
	jobList       JobListModel
	detail        DetailModel
	heatmap       HeatmapModel
	overlay       OverlayModel
	jobForm       JobFormModel
	focus         panel
	showHelp      bool
	confirmDelete bool
	pendingDelete *model.Job
	width         int
	height        int
}

// NewAppModel creates a new root application model.
func NewAppModel(svc *service.Service) AppModel {
	// Collect provider source types for the job list filter bar.
	var sourceTypes []model.SourceType
	for _, p := range svc.Providers() {
		sourceTypes = append(sourceTypes, p.Source())
	}

	m := AppModel{
		svc:     svc,
		jobList: NewJobListModel(sourceTypes),
		detail:  NewDetailModel(),
		heatmap: NewHeatmapModel(),
		overlay: NewOverlayModel(),
		jobForm: NewJobFormModel(sourceTypes),
		focus:   panelJobs,
	}
	m.jobList.SetFocused(true)
	return m
}

// Init starts background job loading and the periodic refresh timer.
func (m AppModel) Init() tea.Cmd {
	return tea.Batch(
		m.loadJobs(),
		m.tickCmd(),
	)
}

// Update handles all messages for the application.
func (m AppModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmds []tea.Cmd

	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		m.layoutPanels()
		m.jobForm.SetSize(m.width, m.height)
		return m, nil

	case tickMsg:
		cmds = append(cmds, m.loadJobs(), m.tickCmd())
		return m, tea.Batch(cmds...)

	case jobsLoadedMsg:
		m.jobList.SetJobs(msg.jobs)
		m.refreshSelectedDetail()
		// Also load history for the selected job.
		if job := m.jobList.SelectedJob(); job != nil {
			cmds = append(cmds, m.loadHistory(job.ID))
		}
		return m, tea.Batch(cmds...)

	case historyLoadedMsg:
		// Only update if the selected job still matches.
		if job := m.jobList.SelectedJob(); job != nil && job.ID == msg.jobID {
			m.heatmap.SetExecutions(msg.executions)
		}
		return m, nil

	case RunFinishedMsg:
		m.overlay.SetResult(msg.Output, msg.ExitCode)
		// Refresh jobs after running.
		cmds = append(cmds, m.loadJobs())
		return m, tea.Batch(cmds...)

	case deleteFinishedMsg:
		cmds = append(cmds, m.loadJobs())
		return m, tea.Batch(cmds...)

	case JobFormSubmitMsg:
		m.jobForm.Hide()
		if msg.Edit {
			cmds = append(cmds, m.updateJob(msg.Job))
		} else {
			cmds = append(cmds, m.createJob(msg.Job))
		}
		return m, tea.Batch(cmds...)

	case tea.KeyMsg:
		// If the overlay is visible, route keys to the overlay.
		if m.overlay.Visible() {
			var cmd tea.Cmd
			m.overlay, cmd = m.overlay.Update(msg)
			if cmd != nil {
				cmds = append(cmds, cmd)
			}
			return m, tea.Batch(cmds...)
		}

		// If the job form is visible, route keys to the form.
		if m.jobForm.Visible() {
			var cmd tea.Cmd
			m.jobForm, cmd = m.jobForm.Update(msg)
			if cmd != nil {
				cmds = append(cmds, cmd)
			}
			return m, tea.Batch(cmds...)
		}

		switch {
		case key.Matches(msg, Keys.Quit):
			return m, tea.Quit

		case key.Matches(msg, Keys.Tab):
			m.cycleFocus()
			m.refreshSelectedDetail()
			if job := m.jobList.SelectedJob(); job != nil {
				cmds = append(cmds, m.loadHistory(job.ID))
			}
			return m, tea.Batch(cmds...)

		case key.Matches(msg, Keys.Refresh):
			cmds = append(cmds, m.loadJobs())
			return m, tea.Batch(cmds...)

		case key.Matches(msg, Keys.RunNow):
			if job := m.jobList.SelectedJob(); job != nil {
				m.overlay.Show(fmt.Sprintf("Running: %s", job.Name))
				m.overlay.SetSize(m.width-4, m.height-4)
				cmds = append(cmds, m.runSelected(job))
			}
			return m, tea.Batch(cmds...)

		case key.Matches(msg, Keys.Delete):
			if m.confirmDelete {
				m.confirmDelete = false
				if m.pendingDelete != nil {
					cmds = append(cmds, m.deleteSelected(m.pendingDelete))
					m.pendingDelete = nil
				}
				return m, tea.Batch(cmds...)
			}
			if job := m.jobList.SelectedJob(); job != nil {
				m.confirmDelete = true
				m.pendingDelete = job
			}
			return m, tea.Batch(cmds...)

		case key.Matches(msg, Keys.New):
			m.jobForm.SetSize(m.width, m.height)
			m.jobForm.Show(nil)
			return m, nil

		case key.Matches(msg, Keys.Edit):
			if job := m.jobList.SelectedJob(); job != nil {
				m.jobForm.SetSize(m.width, m.height)
				m.jobForm.Show(job)
			}
			return m, nil

		case msg.String() == "?":
			m.showHelp = !m.showHelp
			return m, nil

		case key.Matches(msg, Keys.Escape):
			if m.confirmDelete {
				m.confirmDelete = false
				m.pendingDelete = nil
				return m, nil
			}
			return m, nil

		case msg.String() == " ":
			if job := m.jobList.SelectedJob(); job != nil && job.Source != model.SourceCron {
				return m, func() tea.Msg {
					p := m.svc.ProviderFor(job.Source)
					if p != nil {
						p.SetEnabled(*job, !job.Enabled)
					}
					_ = m.svc.RefreshJobs()
					return jobsLoadedMsg{jobs: m.svc.Jobs()}
				}
			}
			return m, nil

		default:
			// Route to focused panel.
			switch m.focus {
			case panelJobs:
				prevJob := m.jobList.SelectedJob()
				var cmd tea.Cmd
				m.jobList, cmd = m.jobList.Update(msg)
				if cmd != nil {
					cmds = append(cmds, cmd)
				}
				// If selected job changed, refresh detail and history.
				newJob := m.jobList.SelectedJob()
				if jobChanged(prevJob, newJob) {
					m.refreshSelectedDetail()
					if newJob != nil {
						cmds = append(cmds, m.loadHistory(newJob.ID))
					}
				}
			case panelDetail:
				// Detail panel has no Update; it's display-only.
			case panelHistory:
				var cmd tea.Cmd
				m.heatmap, cmd = m.heatmap.Update(msg)
				if cmd != nil {
					cmds = append(cmds, cmd)
				}
			}
			return m, tea.Batch(cmds...)
		}
	}

	return m, tea.Batch(cmds...)
}

// View renders the full application UI.
func (m AppModel) View() string {
	if m.overlay.Visible() {
		return m.overlay.View()
	}

	if m.jobForm.Visible() {
		return m.jobForm.View()
	}

	if m.showHelp {
		help := `
  lazycron — Keyboard Shortcuts

  Navigation
    j/k, ↑/↓    Move up/down
    tab          Switch panel focus
    +/-          Zoom history (7/14/30 days)

  Actions
    n            New job
    e            Edit selected job
    d            Delete selected job
    r            Run selected job now
    space        Enable/disable (systemd/launchd)

  Other
    a/c/s/l      Filter by type
    R            Refresh
    ?            Toggle this help
    q            Quit
`
		return FocusedBorder.Width(m.width - 4).Height(m.height - 2).Render(help)
	}

	if m.width == 0 || m.height == 0 {
		return "Loading..."
	}

	leftWidth, rightWidth, topHeight, bottomHeight := m.panelSizes()

	// Build panels with inline titles in borders.
	jobListContent := m.jobList.View()
	jobListBox := RenderPanelWithTitle("Jobs", jobListContent, leftWidth, m.height-2, m.focus == panelJobs)

	detailTitle := "Detail"
	if job := m.jobList.SelectedJob(); job != nil {
		detailTitle = job.Name
		if detailTitle == "" {
			detailTitle = job.ID
		}
	}
	detailContent := m.detail.View()
	detailBox := RenderPanelWithTitle(detailTitle, detailContent, rightWidth, topHeight, m.focus == panelDetail)

	heatmapContent := m.heatmap.View()
	heatmapTitle := fmt.Sprintf("History (%dd)", m.heatmap.Days())
	heatmapBox := RenderPanelWithTitle(heatmapTitle, heatmapContent, rightWidth, bottomHeight, m.focus == panelHistory)

	// Right side: detail on top, heatmap on bottom.
	rightSide := lipgloss.JoinVertical(lipgloss.Left, detailBox, heatmapBox)

	// Main layout: job list on left, right side on right.
	mainView := lipgloss.JoinHorizontal(lipgloss.Top, jobListBox, rightSide)

	// Help bar at bottom.
	helpBar := m.renderHelpBar()

	return lipgloss.JoinVertical(lipgloss.Left, mainView, helpBar)
}

// cycleFocus advances focus to the next panel.
func (m *AppModel) cycleFocus() {
	switch m.focus {
	case panelJobs:
		m.focus = panelDetail
	case panelDetail:
		m.focus = panelHistory
	case panelHistory:
		m.focus = panelJobs
	}
	m.jobList.SetFocused(m.focus == panelJobs)
	m.heatmap.SetFocused(m.focus == panelHistory)
}

// layoutPanels recalculates panel sizes after a resize.
func (m *AppModel) layoutPanels() {
	leftWidth, rightWidth, topHeight, bottomHeight := m.panelSizes()

	m.jobList.SetSize(leftWidth-2, m.height-4)
	m.detail.SetSize(rightWidth-2, topHeight-2)
	m.heatmap.SetSize(rightWidth-2, bottomHeight-2)
	m.overlay.SetSize(m.width-4, m.height-4)
}

// panelSizes calculates the dimensions for each panel area.
func (m AppModel) panelSizes() (leftWidth, rightWidth, topHeight, bottomHeight int) {
	leftWidth = m.width * 40 / 100
	if leftWidth < 20 {
		leftWidth = 20
	}
	rightWidth = m.width - leftWidth

	// Available height for panels (reserve 2 lines for help bar).
	availHeight := m.height - 2

	// Top-right gets 40% of available height, bottom-right gets the rest.
	topHeight = availHeight * 40 / 100
	if topHeight < 6 {
		topHeight = 6
	}
	bottomHeight = availHeight - topHeight

	return
}

// refreshSelectedDetail updates the detail and heatmap for the currently selected job.
func (m *AppModel) refreshSelectedDetail() {
	job := m.jobList.SelectedJob()
	m.detail.SetJob(job)
	if job == nil {
		m.heatmap.SetExecutions(nil)
	}
}


// renderHelpBar renders the keyboard shortcut help at the bottom.
func (m AppModel) renderHelpBar() string {
	if m.confirmDelete && m.pendingDelete != nil {
		return ErrorStyle.Render(fmt.Sprintf(" Delete %s? Press d to confirm, esc to cancel", m.pendingDelete.Name))
	}
	parts := []string{
		"tab:switch",
		"j/k:navigate",
		"n:new",
		"e:edit",
		"r:run",
		"d:delete",
		"space:toggle",
		"R:refresh",
		"+/-:zoom",
		"?:help",
		"q:quit",
	}
	return HelpStyle.Render(" " + strings.Join(parts, "  "))
}

// loadJobs returns a command that refreshes jobs from the service.
func (m AppModel) loadJobs() tea.Cmd {
	svc := m.svc
	return func() tea.Msg {
		_ = svc.RefreshJobs()
		return jobsLoadedMsg{jobs: svc.Jobs()}
	}
}

// loadHistory returns a command that loads execution history for a job.
func (m AppModel) loadHistory(jobID string) tea.Cmd {
	svc := m.svc
	return func() tea.Msg {
		svc.RefreshHistory(time.Now().AddDate(0, 0, -30))
		return historyLoadedMsg{
			jobID:      jobID,
			executions: svc.HistoryFor(jobID),
		}
	}
}

// tickCmd returns a command that sends a tickMsg after 60 seconds.
func (m AppModel) tickCmd() tea.Cmd {
	return tea.Tick(60*time.Second, func(t time.Time) tea.Msg {
		return tickMsg(t)
	})
}

// runSelected executes the selected job's command and returns a RunFinishedMsg.
func (m AppModel) runSelected(job *model.Job) tea.Cmd {
	jobID := job.ID
	command := job.Command
	return func() tea.Msg {
		cmd := exec.Command("sh", "-c", command)
		output, err := cmd.CombinedOutput()

		exitCode := 0
		if err != nil {
			if exitErr, ok := err.(*exec.ExitError); ok {
				exitCode = exitErr.ExitCode()
			} else {
				exitCode = 1
			}
		}

		return RunFinishedMsg{
			JobID:    jobID,
			Output:   string(output),
			ExitCode: exitCode,
		}
	}
}

// deleteSelected deletes the given job.
func (m AppModel) deleteSelected(job *model.Job) tea.Cmd {
	svc := m.svc
	j := *job
	return func() tea.Msg {
		err := svc.Delete(j)
		return deleteFinishedMsg{err: err}
	}
}

// createJob returns a command that creates a new job via the service.
func (m AppModel) createJob(job model.Job) tea.Cmd {
	svc := m.svc
	return func() tea.Msg {
		_ = svc.Create(job)
		return jobsLoadedMsg{jobs: svc.Jobs()}
	}
}

// updateJob returns a command that updates an existing job via the service.
func (m AppModel) updateJob(job model.Job) tea.Cmd {
	svc := m.svc
	return func() tea.Msg {
		_ = svc.Update(job)
		return jobsLoadedMsg{jobs: svc.Jobs()}
	}
}

// jobChanged checks if two job pointers refer to different jobs.
func jobChanged(a, b *model.Job) bool {
	if a == nil && b == nil {
		return false
	}
	if a == nil || b == nil {
		return true
	}
	return a.ID != b.ID
}
