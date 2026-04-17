package schedule

import (
	"testing"
	"time"
)

func TestNextRunsFromCron(t *testing.T) {
	base := time.Date(2026, 4, 17, 12, 0, 0, 0, time.UTC)
	runs, err := NextRunsFromCron("0 2 * * *", base, 3)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(runs) != 3 {
		t.Fatalf("expected 3 runs, got %d", len(runs))
	}
	expected := time.Date(2026, 4, 18, 2, 0, 0, 0, time.UTC)
	if !runs[0].Equal(expected) {
		t.Errorf("first run = %v, want %v", runs[0], expected)
	}
}

func TestNextRunsFromCronInvalid(t *testing.T) {
	base := time.Date(2026, 4, 17, 12, 0, 0, 0, time.UTC)
	_, err := NextRunsFromCron("not a cron expr", base, 3)
	if err == nil {
		t.Error("expected error for invalid cron expression")
	}
}
