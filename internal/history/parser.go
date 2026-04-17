package history

import (
	"time"

	"github.com/lazycron/lazycron/internal/model"
)

type LogParser interface {
	Parse(jobCommand string, since time.Time) ([]model.Execution, error)
}
