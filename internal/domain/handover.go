package domain

import (
	"time"
)

// Handover 交接单实体，需要双方确认。
type Handover struct {
	ID          string    `json:"id"`
	ContainerID string    `json:"container_id"`
	Status      Status    `json:"status"`
	Version     int       `json:"version"`
	Operator    string    `json:"operator"`
	Reviewer    string    `json:"reviewer,omitempty"`
	Notes       string    `json:"notes,omitempty"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// NewHandover 创建交接单，初始状态草稿。
func NewHandover(id, containerID, operator, notes string, now time.Time) (*Handover, error) {
	if id == "" || containerID == "" || operator == "" {
		return nil, NewDomainError("INVALID_INPUT", "id, container_id, operator are required", nil, ErrInvalidInput)
	}
	return &Handover{
		ID:          id,
		ContainerID: containerID,
		Status:      StatusDraft,
		Version:     1,
		Operator:    operator,
		Notes:       notes,
		CreatedAt:   now,
		UpdatedAt:   now,
	}, nil
}

// SubmitForReview 提交复核。
func (h *Handover) SubmitForReview(now time.Time) error {
	if !h.Status.CanTransitionTo(StatusPendingReview, HandoverStatusTransitions) {
		return NewDomainError("INVALID_TRANSITION", "cannot submit for review", map[string]interface{}{"from": h.Status}, ErrInvalidTransition)
	}
	h.Status = StatusPendingReview
	h.Version++
	h.UpdatedAt = now
	return nil
}

// Confirm 复核确认，需提供复核人。
func (h *Handover) Confirm(reviewer string, now time.Time) error {
	if reviewer == "" {
		return NewDomainError("INVALID_INPUT", "reviewer is required", nil, ErrInvalidInput)
	}
	if h.Status != StatusPendingReview {
		return NewDomainError("INVALID_TRANSITION", "handover not pending review", map[string]interface{}{"status": h.Status}, ErrInvalidTransition)
	}
	h.Reviewer = reviewer
	h.Status = StatusConfirmed
	h.Version++
	h.UpdatedAt = now
	return nil
}

// Transition 执行交接单状态迁移。
func (h *Handover) Transition(target Status, now time.Time) error {
	if target == StatusCompleted && h.Reviewer == "" {
		return NewDomainError("REVIEWER_REQUIRED", "reviewer is required before completion", nil, ErrConstraintViolation)
	}
	if !h.Status.CanTransitionTo(target, HandoverStatusTransitions) {
		return NewDomainError("INVALID_TRANSITION", "invalid handover status transition", map[string]interface{}{
			"from": h.Status,
			"to":   target,
		}, ErrInvalidTransition)
	}
	h.Status = target
	h.Version++
	h.UpdatedAt = now
	return nil
}

func (h *Handover) Clone() *Handover {
	cp := *h
	return &cp
}

func (h *Handover) CompletionContext() map[string]interface{} {
	return map[string]interface{}{
		"handover_id": h.ID,
		"container_id": h.ContainerID,
		"status": h.Status,
		"operator": h.Operator,
		"reviewer": h.Reviewer,
	}
}
