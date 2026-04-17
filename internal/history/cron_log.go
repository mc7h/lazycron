package history

import (
	"bufio"
	"fmt"
	"os"
	"regexp"
	"strings"
	"time"

	"github.com/lazycron/lazycron/internal/model"
)

type cronLogEntry struct {
	timestamp time.Time
	user      string
	command   string
}

var cronLogRegex = regexp.MustCompile(
	`^(\w{3})\s+(\d{1,2})\s+(\d{2}):(\d{2}):(\d{2})\s+\S+\s+CRON\[\d+\]:\s+\((\w+)\)\s+CMD\s+\((.+)\)\s*$`,
)

type CronLogParser struct {
	logPaths []string
}

func NewCronLogParser() *CronLogParser {
	paths := []string{
		"/var/log/syslog",
		"/var/log/cron",
		"/var/log/cron.log",
	}
	return &CronLogParser{logPaths: paths}
}

func (p *CronLogParser) Parse(jobCommand string, since time.Time) ([]model.Execution, error) {
	var allExecs []model.Execution
	year := time.Now().Year()

	for _, path := range p.logPaths {
		f, err := os.Open(path)
		if err != nil {
			continue
		}
		scanner := bufio.NewScanner(f)
		for scanner.Scan() {
			entry, ok := parseSyslogLine(scanner.Text(), year)
			if !ok {
				continue
			}
			if entry.timestamp.Before(since) {
				continue
			}
			if matchCommand(entry.command, jobCommand) {
				allExecs = append(allExecs, model.Execution{
					JobID:    "",
					Start:    entry.timestamp,
					Duration: 0,
					ExitCode: -1,
				})
			}
		}
		f.Close()
	}

	return allExecs, nil
}

func parseSyslogLine(line string, year int) (cronLogEntry, bool) {
	matches := cronLogRegex.FindStringSubmatch(line)
	if matches == nil {
		return cronLogEntry{}, false
	}

	month, err := time.Parse("Jan", matches[1])
	if err != nil {
		return cronLogEntry{}, false
	}

	var day, hour, min, sec int
	fmt.Sscanf(matches[2], "%d", &day)
	fmt.Sscanf(matches[3], "%d", &hour)
	fmt.Sscanf(matches[4], "%d", &min)
	fmt.Sscanf(matches[5], "%d", &sec)

	ts := time.Date(year, month.Month(), day, hour, min, sec, 0, time.Local)

	return cronLogEntry{
		timestamp: ts,
		user:      matches[6],
		command:   matches[7],
	}, true
}

func matchCommand(logCmd, jobCmd string) bool {
	logCmd = strings.TrimSpace(logCmd)
	jobCmd = strings.TrimSpace(jobCmd)
	return strings.HasPrefix(logCmd, jobCmd) || strings.HasPrefix(jobCmd, logCmd)
}
