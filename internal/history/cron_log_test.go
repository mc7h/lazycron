package history

import (
	"testing"
	"time"
)

func TestParseSyslogLine(t *testing.T) {
	line := "Apr 17 02:00:01 myhost CRON[12345]: (marc) CMD (/usr/local/bin/backup-db.sh)"
	entry, ok := parseSyslogLine(line, 2026)
	if !ok {
		t.Fatal("expected successful parse")
	}
	if entry.user != "marc" {
		t.Errorf("user = %q, want %q", entry.user, "marc")
	}
	if entry.command != "/usr/local/bin/backup-db.sh" {
		t.Errorf("command = %q, want %q", entry.command, "/usr/local/bin/backup-db.sh")
	}
	expectedTime := time.Date(2026, 4, 17, 2, 0, 1, 0, time.Local)
	if !entry.timestamp.Equal(expectedTime) {
		t.Errorf("timestamp = %v, want %v", entry.timestamp, expectedTime)
	}
}

func TestParseSyslogLineInvalid(t *testing.T) {
	lines := []string{
		"",
		"Apr 17 02:00:01 myhost sshd[999]: some other log",
		"not a log line at all",
	}
	for _, line := range lines {
		t.Run(line, func(t *testing.T) {
			_, ok := parseSyslogLine(line, 2026)
			if ok {
				t.Error("expected parse failure")
			}
		})
	}
}

func TestCronLogParserFromFile(t *testing.T) {
	parser := &CronLogParser{logPaths: []string{"testdata/syslog_sample.txt"}}
	since := time.Date(2026, 4, 15, 0, 0, 0, 0, time.Local)
	execs, err := parser.Parse("/usr/local/bin/backup-db.sh", since)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(execs) != 3 {
		t.Fatalf("expected 3 executions, got %d", len(execs))
	}
	for _, e := range execs {
		if e.ExitCode != -1 {
			t.Errorf("expected ExitCode -1 (unknown), got %d", e.ExitCode)
		}
	}
}
