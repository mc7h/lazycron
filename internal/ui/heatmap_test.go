package ui

import (
	"testing"
	"time"

	"github.com/lazycron/lazycron/internal/model"
)

func TestBuildHeatmapGrid(t *testing.T) {
	base := time.Date(2026, 4, 17, 12, 0, 0, 0, time.Local)
	execs := []model.Execution{
		{Start: time.Date(2026, 4, 17, 2, 0, 0, 0, time.Local), ExitCode: 0},
		{Start: time.Date(2026, 4, 16, 2, 0, 0, 0, time.Local), ExitCode: 0},
		{Start: time.Date(2026, 4, 15, 2, 0, 0, 0, time.Local), ExitCode: 1},
	}

	grid := buildHeatmapGrid(execs, base, 7)
	if len(grid) != 7 {
		t.Fatalf("expected 7 rows, got %d", len(grid))
	}
	apr17 := grid[0]
	if apr17.cells[2] != cellSuccess {
		t.Errorf("Apr 17 hour 2 = %v, want cellSuccess", apr17.cells[2])
	}
	apr15 := grid[2]
	if apr15.cells[2] != cellFailed {
		t.Errorf("Apr 15 hour 2 = %v, want cellFailed", apr15.cells[2])
	}
	apr14 := grid[3]
	for h, c := range apr14.cells {
		if c != cellEmpty {
			t.Errorf("Apr 14 hour %d = %v, want cellEmpty", h, c)
		}
	}
}

func TestRenderHeatmapRow(t *testing.T) {
	row := heatmapRow{
		date:  time.Date(2026, 4, 17, 0, 0, 0, 0, time.Local),
		cells: [24]cellState{},
	}
	row.cells[2] = cellSuccess
	row.cells[14] = cellFailed

	rendered := renderHeatmapRow(row)
	if rendered == "" {
		t.Error("expected non-empty rendered row")
	}
}
