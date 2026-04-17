package schedule

import (
	"fmt"
	"time"

	"github.com/robfig/cron/v3"
)

func NextRunsFromCron(expr string, from time.Time, count int) ([]time.Time, error) {
	parser := cron.NewParser(cron.Minute | cron.Hour | cron.Dom | cron.Month | cron.Dow)
	sched, err := parser.Parse(expr)
	if err != nil {
		return nil, fmt.Errorf("invalid cron expression %q: %w", expr, err)
	}

	runs := make([]time.Time, 0, count)
	t := from
	for i := 0; i < count; i++ {
		t = sched.Next(t)
		runs = append(runs, t)
	}
	return runs, nil
}
