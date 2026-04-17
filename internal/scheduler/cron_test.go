package scheduler

import (
	"testing"

	"github.com/lazycron/lazycron/internal/model"
)

func TestParseCrontabLine(t *testing.T) {
	tests := []struct {
		line    string
		user    string
		index   int
		wantJob model.Job
		wantOk  bool
	}{
		{
			line:  "0 2 * * * /usr/local/bin/backup-db.sh",
			user:  "marc",
			index: 0,
			wantJob: model.Job{
				ID:       "cron:marc:0",
				Name:     "backup-db",
				Schedule: "0 2 * * *",
				Command:  "/usr/local/bin/backup-db.sh",
				Source:   model.SourceCron,
				User:     "marc",
				Enabled:  true,
			},
			wantOk: true,
		},
		{
			line:   "# this is a comment",
			user:   "marc",
			index:  1,
			wantOk: false,
		},
		{
			line:   "",
			user:   "marc",
			index:  2,
			wantOk: false,
		},
		{
			line:   "MAILTO=admin@example.com",
			user:   "marc",
			index:  3,
			wantOk: false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.line, func(t *testing.T) {
			job, ok := parseCrontabLine(tt.line, tt.user, tt.index)
			if ok != tt.wantOk {
				t.Fatalf("parseCrontabLine(%q) ok = %v, want %v", tt.line, ok, tt.wantOk)
			}
			if !ok {
				return
			}
			if job.ID != tt.wantJob.ID {
				t.Errorf("ID = %q, want %q", job.ID, tt.wantJob.ID)
			}
			if job.Name != tt.wantJob.Name {
				t.Errorf("Name = %q, want %q", job.Name, tt.wantJob.Name)
			}
			if job.Schedule != tt.wantJob.Schedule {
				t.Errorf("Schedule = %q, want %q", job.Schedule, tt.wantJob.Schedule)
			}
			if job.Command != tt.wantJob.Command {
				t.Errorf("Command = %q, want %q", job.Command, tt.wantJob.Command)
			}
		})
	}
}

func TestCommandBasename(t *testing.T) {
	tests := []struct {
		cmd  string
		want string
	}{
		{"/usr/local/bin/backup-db.sh", "backup-db"},
		{"/usr/bin/python3 /opt/scripts/cleanup.py", "cleanup"},
		{"echo hello", "echo"},
	}
	for _, tt := range tests {
		t.Run(tt.cmd, func(t *testing.T) {
			got := commandBasename(tt.cmd)
			if got != tt.want {
				t.Errorf("commandBasename(%q) = %q, want %q", tt.cmd, got, tt.want)
			}
		})
	}
}
