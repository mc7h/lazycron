package history

import (
	"testing"
	"time"
)

func TestParseJournalctlOutput(t *testing.T) {
	output := `{"__REALTIME_TIMESTAMP":"1776300001000000","EXIT_STATUS":"0","MESSAGE":"Started"}
{"__REALTIME_TIMESTAMP":"1776386401000000","EXIT_STATUS":"1","MESSAGE":"Failed"}`

	execs, err := parseJournalctlLines(output, "systemd:backup")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(execs) != 2 {
		t.Fatalf("expected 2 executions, got %d", len(execs))
	}
	if execs[0].ExitCode != 0 {
		t.Errorf("first exec exit code = %d, want 0", execs[0].ExitCode)
	}
	if execs[1].ExitCode != 1 {
		t.Errorf("second exec exit code = %d, want 1", execs[1].ExitCode)
	}
}

func TestSystemdLogParserFromFixture(t *testing.T) {
	parser := &SystemdLogParser{}
	execs, err := parser.parseFile("testdata/journalctl_sample.json", "systemd:backup")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(execs) != 3 {
		t.Fatalf("expected 3 executions, got %d", len(execs))
	}
}

func TestParseJournalctlTimestamp(t *testing.T) {
	ts := parseRealtimeTimestamp("1776300001000000")
	if ts.Equal(time.Time{}) {
		t.Error("expected non-zero timestamp")
	}
}
