package store

import (
	"sync"
	"time"

	"github.com/maheshtallada/pulseflow/internal/models"
)

type Memory struct {
	mu   sync.RWMutex
	jobs map[string]*models.Job
}

func NewMemory() *Memory {
	return &Memory{jobs: make(map[string]*models.Job)}
}

func (m *Memory) Save(job *models.Job) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.jobs[job.ID] = job
}

func (m *Memory) Get(id string) (*models.Job, bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	job, ok := m.jobs[id]
	if !ok {
		return nil, false
	}
	copy := *job
	return &copy, true
}

func (m *Memory) Update(id string, fn func(*models.Job)) bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	job, ok := m.jobs[id]
	if !ok {
		return false
	}
	fn(job)
	return true
}

func (m *Memory) Stats() models.Stats {
	m.mu.RLock()
	defer m.mu.RUnlock()
	var s models.Stats
	for _, j := range m.jobs {
		switch j.Status {
		case models.StatusQueued:
			s.Queued++
		case models.StatusRunning:
			s.Running++
		case models.StatusCompleted:
			s.Completed++
		case models.StatusFailed:
			s.Failed++
		}
	}
	return s
}

// PurgeCompleted removes finished jobs older than maxAge.
func (m *Memory) PurgeCompleted(maxAge time.Duration) int {
	cutoff := time.Now().Add(-maxAge)
	m.mu.Lock()
	defer m.mu.Unlock()
	removed := 0
	for id, j := range m.jobs {
		if j.FinishedAt == nil {
			continue
		}
		if j.FinishedAt.Before(cutoff) &&
			(j.Status == models.StatusCompleted || j.Status == models.StatusFailed) {
			delete(m.jobs, id)
			removed++
		}
	}
	return removed
}
