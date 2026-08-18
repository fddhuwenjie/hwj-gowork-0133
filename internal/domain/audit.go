package domain

import "time"

// AuditLog 结构化审计日志实体。
type AuditLog struct {
	ID          int64                  `json:"id"`
	ObjectType  string                 `json:"object_type"`
	ObjectID    string                 `json:"object_id"`
	Action      string                 `json:"action"`
	Operator    string                 `json:"operator"`
	Context     map[string]interface{} `json:"context,omitempty"`
	OccurredAt  time.Time              `json:"occurred_at"`
}

// BackgroundTask 后台任务实体。
type BackgroundTask struct {
	ID             int64      `json:"id"`
	TaskType       string     `json:"task_type"`
	Status         string     `json:"status"` // pending, running, success, failed, terminated
	RetryCount     int        `json:"retry_count"`
	MaxRetries     int        `json:"max_retries"`
	NextRunAt      time.Time  `json:"next_run_at"`
	LastError      string     `json:"last_error,omitempty"`
	TerminalError  string     `json:"terminal_error,omitempty"`
	CreatedAt      time.Time  `json:"created_at"`
	UpdatedAt      time.Time  `json:"updated_at"`
}
