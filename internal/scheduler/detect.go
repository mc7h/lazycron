package scheduler

import (
	"os/exec"
	"runtime"
)

func DetectProviders() []Scheduler {
	var providers []Scheduler

	if _, err := exec.LookPath("crontab"); err == nil {
		providers = append(providers, NewCronProvider())
	}

	if runtime.GOOS == "linux" {
		if _, err := exec.LookPath("systemctl"); err == nil {
			providers = append(providers, NewSystemdProvider())
		}
	}

	if runtime.GOOS == "darwin" {
		if _, err := exec.LookPath("launchctl"); err == nil {
			providers = append(providers, NewLaunchdProvider())
		}
	}

	return providers
}
