package ui

import (
	"fmt"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/key"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/lazycron/lazycron/internal/model"
)

// cellState represents the state of a single hour cell in the heatmap.
type cellState int

const (
	cellEmpty   cellState = iota
	cellSuccess           // exit code 0
	cellFailed            // exit code != 0
	cellRan               // ran but unknown outcome
)

// heatmapRow represents one day in the heatmap grid.
type heatmapRow struct {
	date  time.Time
	cells [24]cellState
}

// HeatmapModel is the Bubble Tea model for the heatmap history panel.
type HeatmapModel struct {
	executions []model.Execution
	grid       []heatmapRow
	days       int // number of days to display (7, 14, or 30)
	scroll     int // scroll offset in the day list
	width      int
	height     int
	focused    bool
}

// NewHeatmapModel creates a new heatmap model with default settings.
func NewHeatmapModel() HeatmapModel {
	return HeatmapModel{
		days: 14,
	}
}

// Init satisfies the tea.Model interface.
func (m HeatmapModel) Init() tea.Cmd {
	return nil
}

// Update handles key messages when the heatmap panel is focused.
func (m HeatmapModel) Update(msg tea.Msg) (HeatmapModel, tea.Cmd) {
	if !m.focused {
		return m, nil
	}

	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch {
		case key.Matches(msg, Keys.Down):
			maxScroll := len(m.grid) - m.visibleRows()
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
		case key.Matches(msg, Keys.ZoomOut):
			switch m.days {
			case 7:
				m.days = 14
			case 14:
				m.days = 30
			}
			m.rebuildGrid()
		case key.Matches(msg, Keys.ZoomIn):
			switch m.days {
			case 30:
				m.days = 14
			case 14:
				m.days = 7
			}
			m.rebuildGrid()
		}
	}

	return m, nil
}

// View renders the heatmap panel.
func (m HeatmapModel) View() string {
	var b strings.Builder

	if len(m.grid) == 0 {
		b.WriteString("\n")
		b.WriteString(DisabledStyle.Render("  No history available.\n  Log access may be required."))
		return b.String()
	}

	visible := m.visibleRows()
	if visible <= 0 {
		visible = len(m.grid)
	}

	end := m.scroll + visible
	if end > len(m.grid) {
		end = len(m.grid)
	}

	for i := m.scroll; i < end; i++ {
		b.WriteString(renderHeatmapRow(m.grid[i]))
		b.WriteString("\n")
	}

	// Hour axis
	b.WriteString(renderHourAxis())
	b.WriteString("\n")

	// Legend
	b.WriteString(renderLegend())

	return b.String()
}

// SetExecutions updates the execution data and rebuilds the grid.
func (m *HeatmapModel) SetExecutions(execs []model.Execution) {
	m.executions = execs
	m.rebuildGrid()
}

// SetSize updates the panel dimensions.
func (m *HeatmapModel) SetSize(width, height int) {
	m.width = width
	m.height = height
}

// SetFocused sets whether this panel has keyboard focus.
func (m *HeatmapModel) SetFocused(focused bool) {
	m.focused = focused
}

// Days returns the current time window in days.
func (m HeatmapModel) Days() int {
	return m.days
}

// rebuildGrid reconstructs the heatmap grid from the current executions.
func (m *HeatmapModel) rebuildGrid() {
	m.grid = buildHeatmapGrid(m.executions, time.Now(), m.days)
	// Clamp scroll after rebuild
	maxScroll := len(m.grid) - m.visibleRows()
	if maxScroll < 0 {
		maxScroll = 0
	}
	if m.scroll > maxScroll {
		m.scroll = maxScroll
	}
}

// visibleRows returns how many day rows fit in the current height.
// Reserves space for title (1), hour axis (1), legend (1), and padding.
func (m HeatmapModel) visibleRows() int {
	rows := m.height - 4
	if rows < 1 {
		rows = len(m.grid)
	}
	return rows
}

// buildHeatmapGrid maps executions to a grid of day rows.
// Index 0 = today (or the reference time's date), index N = N days ago.
func buildHeatmapGrid(execs []model.Execution, now time.Time, days int) []heatmapRow {
	grid := make([]heatmapRow, days)

	// Initialize each row with a date (start of that day).
	todayStart := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	for i := 0; i < days; i++ {
		grid[i] = heatmapRow{
			date: todayStart.AddDate(0, 0, -i),
		}
	}

	// Place each execution into the appropriate cell.
	for _, exec := range execs {
		execDate := time.Date(exec.Start.Year(), exec.Start.Month(), exec.Start.Day(), 0, 0, 0, 0, exec.Start.Location())
		daysAgo := int(todayStart.Sub(execDate).Hours() / 24)

		if daysAgo < 0 || daysAgo >= days {
			continue
		}

		hour := exec.Start.Hour()
		if hour < 0 || hour >= 24 {
			continue
		}

		cell := cellRan
		if exec.ExitCode == 0 {
			cell = cellSuccess
		} else {
			cell = cellFailed
		}

		// A failure overrides a success in the same cell.
		existing := grid[daysAgo].cells[hour]
		if existing == cellEmpty || (existing == cellSuccess && cell == cellFailed) {
			grid[daysAgo].cells[hour] = cell
		}
	}

	return grid
}

// Cell rendering styles using inline lipgloss.
var (
	emptyCellStyle   = lipgloss.NewStyle().Foreground(lipgloss.Color("240"))
	successCellStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("42"))
	failedCellStyle  = lipgloss.NewStyle().Foreground(lipgloss.Color("196"))
	ranCellStyle     = lipgloss.NewStyle().Foreground(lipgloss.Color("229"))
)

// renderHeatmapRow renders a single day row with date label and colored cells.
func renderHeatmapRow(row heatmapRow) string {
	var b strings.Builder

	label := DisabledStyle.Render(row.date.Format("Jan 02"))
	b.WriteString(fmt.Sprintf("%s ", label))

	for _, c := range row.cells {
		switch c {
		case cellEmpty:
			b.WriteString(emptyCellStyle.Render("░"))
		case cellSuccess:
			b.WriteString(successCellStyle.Render("▓"))
		case cellFailed:
			b.WriteString(failedCellStyle.Render("█"))
		case cellRan:
			b.WriteString(ranCellStyle.Render("▓"))
		}
	}

	return b.String()
}

// renderHourAxis renders the 0-23 hour axis below the grid.
func renderHourAxis() string {
	var b strings.Builder
	// Pad to align with the date label (7 chars for "Jan 02" + 1 space).
	b.WriteString("        ")
	for h := 0; h < 24; h++ {
		if h%6 == 0 {
			b.WriteString(DisabledStyle.Render(fmt.Sprintf("%d", h)))
		} else {
			b.WriteString(" ")
		}
	}
	return b.String()
}

// renderLegend renders the legend explaining cell colors.
func renderLegend() string {
	return fmt.Sprintf(
		"%s pass  %s fail  %s empty",
		successCellStyle.Render("▓"),
		failedCellStyle.Render("█"),
		emptyCellStyle.Render("░"),
	)
}
