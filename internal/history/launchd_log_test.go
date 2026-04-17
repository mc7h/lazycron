package history

import "testing"

func TestParseLaunchdLogLine(t *testing.T) {
	line := `{"timestamp":"2026-04-17 02:00:01.000","eventMessage":"Service exited with abnormal code: 0","processID":12345,"subsystem":"com.apple.xpc.launchd"}`
	entry, ok := parseLaunchdLogEntry(line)
	if !ok {
		t.Fatal("expected successful parse")
	}
	if entry.ExitCode != 0 {
		t.Errorf("ExitCode = %d, want 0", entry.ExitCode)
	}
	if entry.Start.IsZero() {
		t.Error("expected non-zero timestamp")
	}
}

func TestParseLaunchdExitCode(t *testing.T) {
	tests := []struct {
		msg  string
		want int
	}{
		{"Service exited with abnormal code: 0", 0},
		{"Service exited with abnormal code: 1", 1},
		{"Service exited with abnormal code: 127", 127},
		{"some other message", -1},
	}
	for _, tt := range tests {
		t.Run(tt.msg, func(t *testing.T) {
			got := parseLaunchdExitCode(tt.msg)
			if got != tt.want {
				t.Errorf("parseLaunchdExitCode(%q) = %d, want %d", tt.msg, got, tt.want)
			}
		})
	}
}
