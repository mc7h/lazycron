package service

import (
	"sync"
	"time"

	"github.com/lazycron/lazycron/internal/model"
	"github.com/lazycron/lazycron/internal/scheduler"
)

type Service struct {
	providers []scheduler.Scheduler
	mu        sync.RWMutex
	jobs      []model.Job
	history   map[string][]model.Execution
}

func New(providers []scheduler.Scheduler) *Service {
	return &Service{
		providers: providers,
		history:   make(map[string][]model.Execution),
	}
}

func (s *Service) Providers() []scheduler.Scheduler {
	return s.providers
}

func (s *Service) RefreshJobs() error {
	var allJobs []model.Job
	for _, p := range s.providers {
		jobs, err := p.List()
		if err != nil {
			continue
		}
		allJobs = append(allJobs, jobs...)
	}
	s.mu.Lock()
	s.jobs = allJobs
	s.mu.Unlock()
	return nil
}

func (s *Service) Jobs() []model.Job {
	s.mu.RLock()
	defer s.mu.RUnlock()
	result := make([]model.Job, len(s.jobs))
	copy(result, s.jobs)
	return result
}

func (s *Service) RefreshHistory(since time.Time) {
	s.mu.RLock()
	jobs := make([]model.Job, len(s.jobs))
	copy(jobs, s.jobs)
	s.mu.RUnlock()

	newHistory := make(map[string][]model.Execution)
	for _, job := range jobs {
		p := s.providerFor(job.Source)
		if p == nil {
			continue
		}
		execs, err := p.History(job, since)
		if err != nil {
			continue
		}
		for i := range execs {
			execs[i].JobID = job.ID
		}
		newHistory[job.ID] = execs
	}

	s.mu.Lock()
	s.history = newHistory
	s.mu.Unlock()
}

func (s *Service) HistoryFor(jobID string) []model.Execution {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.history[jobID]
}

func (s *Service) Create(job model.Job) error {
	p := s.providerFor(job.Source)
	if p == nil {
		return nil
	}
	if err := p.Create(job); err != nil {
		return err
	}
	return s.RefreshJobs()
}

func (s *Service) Update(job model.Job) error {
	p := s.providerFor(job.Source)
	if p == nil {
		return nil
	}
	if err := p.Update(job); err != nil {
		return err
	}
	return s.RefreshJobs()
}

func (s *Service) Delete(job model.Job) error {
	p := s.providerFor(job.Source)
	if p == nil {
		return nil
	}
	if err := p.Delete(job); err != nil {
		return err
	}
	return s.RefreshJobs()
}

func (s *Service) ProviderFor(source model.SourceType) scheduler.Scheduler {
	return s.providerFor(source)
}

func (s *Service) providerFor(source model.SourceType) scheduler.Scheduler {
	for _, p := range s.providers {
		if p.Source() == source {
			return p
		}
	}
	return nil
}
