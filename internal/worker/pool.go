package worker

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"log/slog"
	"strconv"
	"sync"
	"time"

	"github.com/maheshtallada/pulseflow/internal/models"
	"github.com/maheshtallada/pulseflow/internal/store"
)

type Pool struct {
	store    *store.Memory
	jobs     chan string
	workers  int
	wg       sync.WaitGroup
	onceStop sync.Once
}

func NewPool(st *store.Memory, workers int, queueSize int) *Pool {
	if workers < 1 {
		workers = 1
	}
	if queueSize < 1 {
		queueSize = 64
	}
	return &Pool{
		store:   st,
		jobs:    make(chan string, queueSize),
		workers: workers,
	}
}

func (p *Pool) Start(ctx context.Context) {
	for i := 0; i < p.workers; i++ {
		p.wg.Add(1)
		go p.runWorker(ctx, i)
	}
	slog.Info("worker pool started", "workers", p.workers, "queue", cap(p.jobs))
}

func (p *Pool) Enqueue(jobID string) bool {
	select {
	case p.jobs <- jobID:
		return true
	default:
		return false
	}
}

func (p *Pool) QueueLen() int {
	return len(p.jobs)
}

func (p *Pool) Workers() int {
	return p.workers
}

func (p *Pool) QueueCap() int {
	return cap(p.jobs)
}

func (p *Pool) Stop() {
	p.onceStop.Do(func() {
		close(p.jobs)
	})
	p.wg.Wait()
}

func (p *Pool) runWorker(ctx context.Context, id int) {
	defer p.wg.Done()
	slog.Debug("worker online", "id", id)
	for {
		select {
		case <-ctx.Done():
			return
		case jobID, ok := <-p.jobs:
			if !ok {
				return
			}
			p.process(jobID)
		}
	}
}

func (p *Pool) process(jobID string) {
	now := time.Now()
	ok := p.store.Update(jobID, func(j *models.Job) {
		j.Status = models.StatusRunning
		j.StartedAt = &now
	})
	if !ok {
		return
	}

	job, _ := p.store.Get(jobID)
	result, err := execute(job.Type, job.Payload)
	finished := time.Now()

	p.store.Update(jobID, func(j *models.Job) {
		j.FinishedAt = &finished
		if err != nil {
			j.Status = models.StatusFailed
			j.Error = err.Error()
			return
		}
		j.Status = models.StatusCompleted
		j.Result = result
	})
}

func execute(t models.JobType, payload string) (string, error) {
	switch t {
	case models.TypeEcho:
		return payload, nil
	case models.TypeHash:
		sum := sha256.Sum256([]byte(payload))
		return hex.EncodeToString(sum[:]), nil
	case models.TypeSleep:
		ms, err := parseSleepMS(payload)
		if err != nil {
			return "", err
		}
		time.Sleep(time.Duration(ms) * time.Millisecond)
		return "slept_ms:" + payload, nil
	default:
		return "", errUnknownType
	}
}

var errUnknownType = &jobError{msg: "unknown job type"}

type jobError struct{ msg string }

func (e *jobError) Error() string { return e.msg }

func parseSleepMS(s string) (int, error) {
	if d, err := time.ParseDuration(s); err == nil {
		ms := int(d.Milliseconds())
		if ms < 0 || ms > 30000 {
			return 0, &jobError{msg: "sleep duration must be 0-30s"}
		}
		return ms, nil
	}
	ms, err := strconv.Atoi(s)
	if err != nil || ms < 0 || ms > 30000 {
		return 0, &jobError{msg: "sleep ms must be 0-30000"}
	}
	return ms, nil
}
