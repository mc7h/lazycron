package scheduler

import (
	"fmt"
	"os"
	"os/exec"
	"os/user"
	"path/filepath"
	"strings"
	"time"

	"github.com/lazycron/lazycron/internal/history"
	"github.com/lazycron/lazycron/internal/model"
	"howett.net/plist"
)

type LaunchdProvider struct {
	agentDirs []string
	user      string
}

func NewLaunchdProvider() *LaunchdProvider {
	u, _ := user.Current()
	username := "unknown"
	homeDir := ""
	if u != nil {
		username = u.Username
		homeDir = u.HomeDir
	}

	dirs := []string{
		filepath.Join(homeDir, "Library", "LaunchAgents"),
		"/Library/LaunchAgents",
		"/Library/LaunchDaemons",
	}
	return &LaunchdProvider{agentDirs: dirs, user: username}
}

func (l *LaunchdProvider) Name() string            { return "launchd" }
func (l *LaunchdProvider) Source() model.SourceType { return model.SourceLaunchd }

func (l *LaunchdProvider) List() ([]model.Job, error) {
	var jobs []model.Job
	for _, dir := range l.agentDirs {
		entries, err := os.ReadDir(dir)
		if err != nil {
			continue
		}
		for _, entry := range entries {
			if !strings.HasSuffix(entry.Name(), ".plist") {
				continue
			}
			path := filepath.Join(dir, entry.Name())
			data, err := readPlist(path)
			if err != nil {
				continue
			}
			job, err := plistToJob(data, path)
			if err != nil {
				continue
			}
			job.User = l.user
			jobs = append(jobs, job)
		}
	}
	return jobs, nil
}

func readPlist(path string) (map[string]interface{}, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	var data map[string]interface{}
	decoder := plist.NewDecoder(f)
	if err := decoder.Decode(&data); err != nil {
		return nil, err
	}
	return data, nil
}

func plistToJob(data map[string]interface{}, path string) (model.Job, error) {
	label, ok := data["Label"].(string)
	if !ok {
		return model.Job{}, fmt.Errorf("missing Label in plist")
	}

	command := extractCommand(data)
	schedule := extractSchedule(data)

	disabled := false
	if d, ok := data["Disabled"].(bool); ok {
		disabled = d
	}

	return model.Job{
		ID:       fmt.Sprintf("launchd:%s", label),
		Name:     label,
		Schedule: schedule,
		Command:  command,
		Source:   model.SourceLaunchd,
		Enabled:  !disabled,
	}, nil
}

func extractCommand(data map[string]interface{}) string {
	if args, ok := data["ProgramArguments"].([]interface{}); ok && len(args) > 0 {
		strs := make([]string, len(args))
		for i, a := range args {
			strs[i] = fmt.Sprintf("%v", a)
		}
		return strings.Join(strs, " ")
	}
	if prog, ok := data["Program"].(string); ok {
		return prog
	}
	return ""
}

func extractSchedule(data map[string]interface{}) string {
	if interval, ok := data["StartInterval"]; ok {
		switch v := interval.(type) {
		case int:
			return fmt.Sprintf("every %d seconds", v)
		case uint64:
			return fmt.Sprintf("every %d seconds", v)
		case int64:
			return fmt.Sprintf("every %d seconds", v)
		case float64:
			return fmt.Sprintf("every %d seconds", int(v))
		}
	}
	if cal, ok := data["StartCalendarInterval"]; ok {
		switch v := cal.(type) {
		case map[string]interface{}:
			return describeCalendarInterval(v)
		case []interface{}:
			if len(v) > 0 {
				if m, ok := v[0].(map[string]interface{}); ok {
					return describeCalendarInterval(m)
				}
			}
		}
	}
	return "unknown schedule"
}

func describeCalendarInterval(m map[string]interface{}) string {
	hour := getIntKey(m, "Hour", -1)
	minute := getIntKey(m, "Minute", 0)
	weekday := getIntKey(m, "Weekday", -1)
	day := getIntKey(m, "Day", -1)

	timeStr := fmt.Sprintf("%02d:%02d", hour, minute)
	if hour == -1 {
		timeStr = fmt.Sprintf("xx:%02d", minute)
	}

	if day > 0 {
		return fmt.Sprintf("monthly on day %d at %s", day, timeStr)
	}
	if weekday >= 0 {
		dayNames := []string{"Sunday", "Monday", "Tuesday", "Wednesday", "Thursday", "Friday", "Saturday"}
		name := "unknown"
		if weekday < len(dayNames) {
			name = dayNames[weekday]
		}
		return fmt.Sprintf("weekly on %s at %s", name, timeStr)
	}
	return fmt.Sprintf("daily at %s", timeStr)
}

func getIntKey(m map[string]interface{}, key string, def int) int {
	v, ok := m[key]
	if !ok {
		return def
	}
	switch n := v.(type) {
	case int:
		return n
	case int64:
		return int(n)
	case uint64:
		return int(n)
	case float64:
		return int(n)
	}
	return def
}

func (l *LaunchdProvider) Create(job model.Job) error {
	u, _ := user.Current()
	dir := filepath.Join(u.HomeDir, "Library", "LaunchAgents")
	label := fmt.Sprintf("com.lazycron.%s", job.Name)
	path := filepath.Join(dir, label+".plist")

	data := map[string]interface{}{
		"Label":            label,
		"ProgramArguments": strings.Fields(job.Command),
	}
	addScheduleToPlist(data, job.Schedule)

	if err := writePlist(path, data); err != nil {
		return err
	}

	out, err := exec.Command("launchctl", "load", path).CombinedOutput()
	if err != nil {
		return fmt.Errorf("launchctl load: %w: %s", err, out)
	}
	return nil
}

func (l *LaunchdProvider) Update(job model.Job) error {
	label := strings.TrimPrefix(job.ID, "launchd:")
	u, _ := user.Current()

	path := findPlistPath(l.agentDirs, label)
	if path == "" {
		path = filepath.Join(u.HomeDir, "Library", "LaunchAgents", label+".plist")
	}

	exec.Command("launchctl", "unload", path).Run()

	data := map[string]interface{}{
		"Label":            label,
		"ProgramArguments": strings.Fields(job.Command),
	}
	addScheduleToPlist(data, job.Schedule)

	if err := writePlist(path, data); err != nil {
		return err
	}

	out, err := exec.Command("launchctl", "load", path).CombinedOutput()
	if err != nil {
		return fmt.Errorf("launchctl load: %w: %s", err, out)
	}
	return nil
}

func (l *LaunchdProvider) Delete(job model.Job) error {
	label := strings.TrimPrefix(job.ID, "launchd:")
	path := findPlistPath(l.agentDirs, label)
	if path == "" {
		return fmt.Errorf("plist not found for %s", label)
	}
	exec.Command("launchctl", "unload", path).Run()
	return os.Remove(path)
}

func (l *LaunchdProvider) SetEnabled(job model.Job, enabled bool) error {
	label := strings.TrimPrefix(job.ID, "launchd:")
	path := findPlistPath(l.agentDirs, label)
	if path == "" {
		return fmt.Errorf("plist not found for %s", label)
	}
	if enabled {
		out, err := exec.Command("launchctl", "load", path).CombinedOutput()
		if err != nil {
			return fmt.Errorf("launchctl load: %w: %s", err, out)
		}
	} else {
		out, err := exec.Command("launchctl", "unload", path).CombinedOutput()
		if err != nil {
			return fmt.Errorf("launchctl unload: %w: %s", err, out)
		}
	}
	return nil
}

func (l *LaunchdProvider) History(job model.Job, since time.Time) ([]model.Execution, error) {
	label := strings.TrimPrefix(job.ID, "launchd:")
	parser := history.NewLaunchdLogParser()
	execs, err := parser.Parse(label, since)
	if err != nil {
		return nil, err
	}
	for i := range execs {
		execs[i].JobID = job.ID
	}
	return execs, nil
}

func findPlistPath(dirs []string, label string) string {
	for _, dir := range dirs {
		path := filepath.Join(dir, label+".plist")
		if _, err := os.Stat(path); err == nil {
			return path
		}
	}
	return ""
}

func writePlist(path string, data map[string]interface{}) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	encoder := plist.NewEncoder(f)
	encoder.Indent("\t")
	return encoder.Encode(data)
}

func addScheduleToPlist(data map[string]interface{}, schedule string) {
	if strings.HasPrefix(schedule, "every ") && strings.HasSuffix(schedule, " seconds") {
		s := strings.TrimPrefix(schedule, "every ")
		s = strings.TrimSuffix(s, " seconds")
		var n int
		fmt.Sscanf(s, "%d", &n)
		data["StartInterval"] = n
		return
	}
	data["StartCalendarInterval"] = map[string]interface{}{
		"Hour":   0,
		"Minute": 0,
	}
}
