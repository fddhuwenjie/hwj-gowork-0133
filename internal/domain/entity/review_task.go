package entity

import "time"

type ReviewStatus string

const (
	ReviewPending   ReviewStatus = "PENDING"
	ReviewInProgress ReviewStatus = "IN_PROGRESS"
	ReviewCompleted ReviewStatus = "COMPLETED"
	ReviewCancelled ReviewStatus = "CANCELLED"
)

type ReviewTask struct {
	ID                int64        `json:"id"`
	TaskNo            string       `json:"task_no"`
	RelatedEntityType string       `json:"related_entity_type"`
	RelatedEntityID   int64        `json:"related_entity_id"`
	ReviewType        string       `json:"review_type"`
	Status            ReviewStatus `json:"status"`
	AssignedTo        string       `json:"assigned_to,omitempty"`
	CreatedAt         time.Time    `json:"created_at"`
	CompletedAt       *time.Time   `json:"completed_at,omitempty"`
}
