package scheduler

import (
	"testing"

	"github.com/lazycron/lazycron/internal/model"
)

func TestParseSystemctlListTimers(t *testing.T) {
	output := `NEXT                         LEFT       LAST                         PASSED    UNIT                         ACTIVATES
Thu 2026-04-18 02:00:00 UTC  12h left   Wed 2026-04-17 02:00:00 UTC  1h ago    backup.timer                 backup.service
Thu 2026-04-18 00:00:00 UTC  10h left   Wed 2026-04-17 00:00:00 UTC  3h ago    logrotate.timer              logrotate.service

2 timers listed.`

	jobs := parseSystemctlListTimers(output)
	if len(jobs) != 2 {
		t.Fatalf("expected 2 jobs, got %d", len(jobs))
	}
	if jobs[0].Name != "backup" {
		t.Errorf("Name = %q, want %q", jobs[0].Name, "backup")
	}
	if jobs[0].Source != model.SourceSystemd {
		t.Errorf("Source = %v, want %v", jobs[0].Source, model.SourceSystemd)
	}
	if jobs[0].ID != "systemd:backup" {
		t.Errorf("ID = %q, want %q", jobs[0].ID, "systemd:backup")
	}
	if jobs[1].Name != "logrotate" {
		t.Errorf("Name = %q, want %q", jobs[1].Name, "logrotate")
	}
	if jobs[1].ID != "systemd:logrotate" {
		t.Errorf("ID = %q, want %q", jobs[1].ID, "systemd:logrotate")
	}
}

func TestParseSystemctlListTimersEmpty(t *testing.T) {
	output := `NEXT LEFT LAST PASSED UNIT ACTIVATES

0 timers listed.`

	jobs := parseSystemctlListTimers(output)
	if len(jobs) != 0 {
		t.Fatalf("expected 0 jobs, got %d", len(jobs))
	}
}

