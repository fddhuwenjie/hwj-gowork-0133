package entity

import "time"

type TaskStatus string

const (
	TaskPending TaskStatus = "PENDING"
	TaskRunning TaskStatus = "RUNNING"
	TaskSuccess TaskStatus = "SUCCESS"
	TaskFailed  TaskStatus = "FAILED"
)

type BackgroundTask struct {
	ID            int64      `json:"id"`
	TaskType      string     `json:"task_type"`
	Payload       string     `json:"payload"`
	Status        TaskStatus `json:"status"`
	MaxAttempts   int        `json:"max_attempts"`
	Attempts      int        `json:"attempts"`
	NextAttemptAt *time.Time `json:"next_attempt_at,omitempty"`
	LastError     string     `json:"last_error,omitempty"`
	CreatedAt     time.Time  `json:"created_at"`
	UpdatedAt     time.Time  `json:"updated_at"`
}
