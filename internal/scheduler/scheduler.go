package scheduler

import (
	"time"

	"github.com/lazycron/lazycron/internal/model"
)

type Scheduler interface {
	Name() string
	Source() model.SourceType
	List() ([]model.Job, error)
	Create(job model.Job) error
	Update(job model.Job) error
	Delete(job model.Job) error
	SetEnabled(job model.Job, enabled bool) error
	History(job model.Job, since time.Time) ([]model.Execution, error)
}
