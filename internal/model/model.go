package model

import "time"

type SourceType int

const (
	SourceCron SourceType = iota
	SourceSystemd
	SourceLaunchd
)

func (s SourceType) String() string {
	switch s {
	case SourceCron:
		return "cron"
	case SourceSystemd:
		return "systemd"
	case SourceLaunchd:
		return "launchd"
	default:
		return "unknown"
	}
}

type Job struct {
	ID       string
	Name     string
	Schedule string
	Command  string
	Source   SourceType
	User     string
	Enabled  bool
	NextRun  time.Time
}

type Execution struct {
	JobID    string
	Start    time.Time
	Duration time.Duration
	ExitCode int
}
