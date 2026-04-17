package history

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"time"

	"github.com/lazycron/lazycron/internal/model"
)

type SystemdLogParser struct{}

func NewSystemdLogParser() *SystemdLogParser {
	return &SystemdLogParser{}
}

func (p *SystemdLogParser) Parse(jobID string, since time.Time) ([]model.Execution, error) {
	name := strings.TrimPrefix(jobID, "systemd:")
	sinceStr := since.Format("2006-01-02 15:04:05")
	out, err := exec.Command("journalctl", "-u", name+".service", "--since", sinceStr, "--output=json", "--no-pager").CombinedOutput()
	if err != nil {
		return nil, fmt.Errorf("journalctl: %w: %s", err, out)
	}
	return parseJournalctlLines(string(out), jobID)
}

func (p *SystemdLogParser) parseFile(path string, jobID string) ([]model.Execution, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	var execs []model.Execution
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}
		var entry map[string]interface{}
		if err := json.Unmarshal([]byte(line), &entry); err != nil {
			continue
		}
		e := journalEntryToExecution(entry, jobID)
		execs = append(execs, e)
	}
	return execs, nil
}

func parseJournalctlLines(output string, jobID string) ([]model.Execution, error) {
	var execs []model.Execution
	for _, line := range strings.Split(output, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		var entry map[string]interface{}
		if err := json.Unmarshal([]byte(line), &entry); err != nil {
			continue
		}
		execs = append(execs, journalEntryToExecution(entry, jobID))
	}
	return execs, nil
}

func journalEntryToExecution(entry map[string]interface{}, jobID string) model.Execution {
	tsStr, _ := entry["__REALTIME_TIMESTAMP"].(string)
	ts := parseRealtimeTimestamp(tsStr)

	exitCode := -1
	if code, ok := entry["EXIT_STATUS"].(string); ok {
		fmt.Sscanf(code, "%d", &exitCode)
	}

	return model.Execution{
		JobID:    jobID,
		Start:    ts,
		ExitCode: exitCode,
	}
}

func parseRealtimeTimestamp(s string) time.Time {
	var usec int64
	fmt.Sscanf(s, "%d", &usec)
	if usec == 0 {
		return time.Time{}
	}
	return time.Unix(usec/1_000_000, (usec%1_000_000)*1000)
}
