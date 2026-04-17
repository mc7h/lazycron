package scheduler

import (
	"fmt"
	"os/exec"
	"strings"
	"time"

	"github.com/lazycron/lazycron/internal/history"
	"github.com/lazycron/lazycron/internal/model"
)

type SystemdProvider struct{}

func NewSystemdProvider() *SystemdProvider {
	return &SystemdProvider{}
}

func (s *SystemdProvider) Name() string            { return "systemd" }
func (s *SystemdProvider) Source() model.SourceType { return model.SourceSystemd }

func (s *SystemdProvider) List() ([]model.Job, error) {
	out, err := exec.Command("systemctl", "list-timers", "--all", "--no-pager").CombinedOutput()
	if err != nil {
		return nil, fmt.Errorf("systemctl list-timers: %w: %s", err, out)
	}
	return parseSystemctlListTimers(string(out)), nil
}

func parseSystemctlListTimers(output string) []model.Job {
	var jobs []model.Job
	lines := strings.Split(output, "\n")
	for i, line := range lines {
		if i == 0 {
			continue
		}
		line = strings.TrimSpace(line)
		if line == "" || strings.HasSuffix(line, "listed.") {
			continue
		}
		fields := strings.Fields(line)
		if len(fields) < 8 {
			continue
		}
		unitField := ""
		activatesField := ""
		for j, f := range fields {
			if strings.HasSuffix(f, ".timer") {
				unitField = f
				if j+1 < len(fields) {
					activatesField = fields[j+1]
				}
				break
			}
		}
		if unitField == "" {
			continue
		}

		timerName := strings.TrimSuffix(unitField, ".timer")
		_ = activatesField

		nextStr := strings.Join(fields[:3], " ")
		nextRun, _ := time.Parse("Mon 2006-01-02 15:04:05 MST", nextStr)

		enabled := isTimerEnabled(timerName)

		jobs = append(jobs, model.Job{
			ID:      fmt.Sprintf("systemd:%s", timerName),
			Name:    timerName,
			Source:  model.SourceSystemd,
			Enabled: enabled,
			NextRun: nextRun,
		})
	}
	return jobs
}

func isTimerEnabled(name string) bool {
	out, err := exec.Command("systemctl", "is-enabled", name+".timer").CombinedOutput()
	if err != nil {
		return false
	}
	return strings.TrimSpace(string(out)) == "enabled"
}

func (s *SystemdProvider) Create(job model.Job) error {
	serviceName := job.Name
	serviceContent := fmt.Sprintf("[Unit]\nDescription=%s\n\n[Service]\nType=oneshot\nExecStart=%s\n", serviceName, job.Command)
	timerContent := fmt.Sprintf("[Unit]\nDescription=Timer for %s\n\n[Timer]\nOnCalendar=%s\nPersistent=true\n\n[Install]\nWantedBy=timers.target\n", serviceName, job.Schedule)

	servicePath := fmt.Sprintf("/etc/systemd/system/%s.service", serviceName)
	timerPath := fmt.Sprintf("/etc/systemd/system/%s.timer", serviceName)

	if err := writeWithSudo(servicePath, serviceContent); err != nil {
		return err
	}
	if err := writeWithSudo(timerPath, timerContent); err != nil {
		return err
	}
	if out, err := exec.Command("sudo", "systemctl", "daemon-reload").CombinedOutput(); err != nil {
		return fmt.Errorf("daemon-reload: %w: %s", err, out)
	}
	if out, err := exec.Command("sudo", "systemctl", "enable", "--now", serviceName+".timer").CombinedOutput(); err != nil {
		return fmt.Errorf("enable timer: %w: %s", err, out)
	}
	return nil
}

func (s *SystemdProvider) Update(job model.Job) error {
	if err := s.Delete(job); err != nil {
		return err
	}
	return s.Create(job)
}

func (s *SystemdProvider) Delete(job model.Job) error {
	name := strings.TrimPrefix(job.ID, "systemd:")
	exec.Command("sudo", "systemctl", "stop", name+".timer").Run()
	exec.Command("sudo", "systemctl", "disable", name+".timer").Run()
	exec.Command("sudo", "rm", fmt.Sprintf("/etc/systemd/system/%s.timer", name)).Run()
	exec.Command("sudo", "rm", fmt.Sprintf("/etc/systemd/system/%s.service", name)).Run()
	exec.Command("sudo", "systemctl", "daemon-reload").Run()
	return nil
}

func (s *SystemdProvider) SetEnabled(job model.Job, enabled bool) error {
	name := strings.TrimPrefix(job.ID, "systemd:")
	action := "enable"
	if !enabled {
		action = "disable"
	}
	out, err := exec.Command("sudo", "systemctl", action, name+".timer").CombinedOutput()
	if err != nil {
		return fmt.Errorf("systemctl %s: %w: %s", action, err, out)
	}
	return nil
}

func (s *SystemdProvider) History(job model.Job, since time.Time) ([]model.Execution, error) {
	parser := history.NewSystemdLogParser()
	return parser.Parse(job.ID, since)
}

func writeWithSudo(path string, content string) error {
	cmd := exec.Command("sudo", "tee", path)
	cmd.Stdin = strings.NewReader(content)
	out, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("write %s: %w: %s", path, err, out)
	}
	return nil
}
