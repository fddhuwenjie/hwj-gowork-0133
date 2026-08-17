package entity

import "time"

type BatchStatus string

const (
	BatchRunning BatchStatus = "RUNNING"
	BatchPartial BatchStatus = "PARTIAL"
	BatchSuccess BatchStatus = "SUCCESS"
	BatchFailed  BatchStatus = "FAILED"
)

type ExecutionBatch struct {
	ID           int64       `json:"id"`
	BatchNo      string      `json:"batch_no"`
	OperationType string     `json:"operation_type"`
	TotalCount   int         `json:"total_count"`
	SuccessCount int         `json:"success_count"`
	FailedCount  int         `json:"failed_count"`
	Status       BatchStatus `json:"status"`
	CreatedAt    time.Time   `json:"created_at"`
	UpdatedAt    time.Time   `json:"updated_at"`
}
