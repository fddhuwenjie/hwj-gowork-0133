package entity

import "time"

type PrecoolStatus string

const (
	PrecoolPending   PrecoolStatus = "PENDING"
	PrecoolRunning   PrecoolStatus = "RUNNING"
	PrecoolCompleted PrecoolStatus = "COMPLETED"
	PrecoolFailed    PrecoolStatus = "FAILED"
)

type ContainerPrecool struct {
	ID             int64         `json:"id"`
	TaskNo         string        `json:"task_no"`
	TransportBoxID int64         `json:"transport_box_id"`
	Status         PrecoolStatus `json:"status"`
	StartedAt      *time.Time    `json:"started_at,omitempty"`
	CompletedAt    *time.Time    `json:"completed_at,omitempty"`
	Operator       string        `json:"operator,omitempty"`
}
