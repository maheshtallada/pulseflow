package api

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/maheshtallada/pulseflow/internal/models"
	"github.com/maheshtallada/pulseflow/internal/store"
	"github.com/maheshtallada/pulseflow/internal/worker"
)

type Handler struct {
	store  *store.Memory
	pool   *worker.Pool
}

func NewHandler(st *store.Memory, pool *worker.Pool) *Handler {
	return &Handler{store: st, pool: pool}
}

func (h *Handler) Health(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"status":  "ok",
		"service": "pulseflow",
		"time":    time.Now().UTC(),
	})
}

func (h *Handler) CreateJob(c *gin.Context) {
	var req models.CreateJobRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	job := &models.Job{
		ID:        uuid.NewString(),
		Type:      req.Type,
		Payload:   req.Payload,
		Status:    models.StatusQueued,
		CreatedAt: time.Now().UTC(),
	}
	h.store.Save(job)

	if !h.pool.Enqueue(job.ID) {
		h.store.Update(job.ID, func(j *models.Job) {
			j.Status = models.StatusFailed
			j.Error = "job queue is full"
			now := time.Now().UTC()
			j.FinishedAt = &now
		})
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "queue full", "job_id": job.ID})
		return
	}

	c.JSON(http.StatusAccepted, job)
}

func (h *Handler) GetJob(c *gin.Context) {
	id := c.Param("id")
	job, ok := h.store.Get(id)
	if !ok {
		c.JSON(http.StatusNotFound, gin.H{"error": "job not found"})
		return
	}
	c.JSON(http.StatusOK, job)
}

func (h *Handler) Stats(c *gin.Context) {
	s := h.store.Stats()
	s.Workers = h.pool.Workers()
	s.QueueCap = h.pool.QueueCap()
	c.JSON(http.StatusOK, s)
}
