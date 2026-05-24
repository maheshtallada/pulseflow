package models

import "time"

type JobStatus string

const (
	StatusQueued    JobStatus = "queued"
	StatusRunning   JobStatus = "running"
	StatusCompleted JobStatus = "completed"
	StatusFailed    JobStatus = "failed"
)

type JobType string

const (
	TypeEcho  JobType = "echo"
	TypeHash  JobType = "hash"
	TypeSleep JobType = "sleep"
)

type Job struct {
	ID        string    `json:"id"`
	Type      JobType   `json:"type"`
	Payload   string    `json:"payload"`
	Status    JobStatus `json:"status"`
	Result    string    `json:"result,omitempty"`
	Error     string    `json:"error,omitempty"`
	CreatedAt time.Time `json:"created_at"`
	StartedAt *time.Time `json:"started_at,omitempty"`
	FinishedAt *time.Time `json:"finished_at,omitempty"`
}

type CreateJobRequest struct {
	Type    JobType `json:"type" binding:"required,oneof=echo hash sleep"`
	Payload string  `json:"payload" binding:"required,max=4096"`
}

type Stats struct {
	Queued    int `json:"queued"`
	Running   int `json:"running"`
	Completed int `json:"completed"`
	Failed    int `json:"failed"`
	Workers   int `json:"workers"`
	QueueCap  int `json:"queue_capacity"`
}
