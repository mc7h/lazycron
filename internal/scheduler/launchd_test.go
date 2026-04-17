package scheduler

import (
	"testing"

	"github.com/lazycron/lazycron/internal/model"
)

func TestParsePlistToJob(t *testing.T) {
	plistData := map[string]interface{}{
		"Label":            "com.example.backup",
		"ProgramArguments": []interface{}{"/usr/local/bin/backup.sh", "--full"},
		"StartCalendarInterval": map[string]interface{}{
			"Hour":   2,
			"Minute": 0,
		},
	}

	job, err := plistToJob(plistData, "/Users/marc/Library/LaunchAgents/com.example.backup.plist")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if job.ID != "launchd:com.example.backup" {
		t.Errorf("ID = %q, want %q", job.ID, "launchd:com.example.backup")
	}
	if job.Name != "com.example.backup" {
		t.Errorf("Name = %q, want %q", job.Name, "com.example.backup")
	}
	if job.Command != "/usr/local/bin/backup.sh --full" {
		t.Errorf("Command = %q, want %q", job.Command, "/usr/local/bin/backup.sh --full")
	}
	if job.Source != model.SourceLaunchd {
		t.Errorf("Source = %v, want %v", job.Source, model.SourceLaunchd)
	}
}

func TestParsePlistWithProgram(t *testing.T) {
	plistData := map[string]interface{}{
		"Label":         "com.example.simple",
		"Program":       "/usr/local/bin/simple.sh",
		"StartInterval": 3600,
	}

	job, err := plistToJob(plistData, "/Users/marc/Library/LaunchAgents/com.example.simple.plist")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if job.Command != "/usr/local/bin/simple.sh" {
		t.Errorf("Command = %q, want %q", job.Command, "/usr/local/bin/simple.sh")
	}
	if job.Schedule != "every 3600 seconds" {
		t.Errorf("Schedule = %q, want %q", job.Schedule, "every 3600 seconds")
	}
}

func TestDescribeCalendarInterval(t *testing.T) {
	tests := []struct {
		interval map[string]interface{}
		want     string
	}{
		{map[string]interface{}{"Hour": 2, "Minute": 0}, "daily at 02:00"},
		{map[string]interface{}{"Weekday": 1, "Hour": 9, "Minute": 30}, "weekly on Monday at 09:30"},
		{map[string]interface{}{"Day": 1, "Hour": 0, "Minute": 0}, "monthly on day 1 at 00:00"},
	}
	for _, tt := range tests {
		t.Run(tt.want, func(t *testing.T) {
			got := describeCalendarInterval(tt.interval)
			if got != tt.want {
				t.Errorf("describeCalendarInterval() = %q, want %q", got, tt.want)
			}
		})
	}
}
