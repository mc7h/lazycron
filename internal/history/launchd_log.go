package history

import (
	"encoding/json"
	"fmt"
	"os/exec"
	"regexp"
	"strings"
	"time"

	"github.com/lazycron/lazycron/internal/model"
)

type LaunchdLogParser struct{}

func NewLaunchdLogParser() *LaunchdLogParser {
	return &LaunchdLogParser{}
}

func (p *LaunchdLogParser) Parse(label string, since time.Time) ([]model.Execution, error) {
	sinceStr := since.Format("2006-01-02 15:04:05")
	predicate := fmt.Sprintf(`subsystem == "com.apple.xpc.launchd" AND eventMessage CONTAINS "%s"`, label)
	out, err := exec.Command("log", "show", "--predicate", predicate, "--start", sinceStr, "--style", "json").CombinedOutput()
	if err != nil {
		return nil, fmt.Errorf("log show: %w: %s", err, out)
	}
	return parseLaunchdLogOutput(string(out))
}

func parseLaunchdLogOutput(output string) ([]model.Execution, error) {
	var execs []model.Execution
	for _, line := range strings.Split(output, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		e, ok := parseLaunchdLogEntry(line)
		if ok {
			execs = append(execs, e)
		}
	}
	return execs, nil
}

func parseLaunchdLogEntry(line string) (model.Execution, bool) {
	var entry map[string]interface{}
	if err := json.Unmarshal([]byte(line), &entry); err != nil {
		return model.Execution{}, false
	}

	tsStr, _ := entry["timestamp"].(string)
	ts, err := time.Parse("2006-01-02 15:04:05.000", tsStr)
	if err != nil {
		return model.Execution{}, false
	}

	msg, _ := entry["eventMessage"].(string)
	exitCode := parseLaunchdExitCode(msg)

	return model.Execution{
		Start:    ts,
		ExitCode: exitCode,
	}, true
}

var exitCodeRegex = regexp.MustCompile(`exited with abnormal code: (\d+)`)

func parseLaunchdExitCode(msg string) int {
	matches := exitCodeRegex.FindStringSubmatch(msg)
	if matches == nil {
		return -1
	}
	var code int
	fmt.Sscanf(matches[1], "%d", &code)
	return code
}
