package domain

import (
	"time"
)

// Container 转运箱聚合根。
type Container struct {
	ID          string     `json:"id"`
	Code        string     `json:"code"`
	Status      Status     `json:"status"`
	Version     int        `json:"version"`
	LoggerID    string     `json:"logger_id,omitempty"`
	PlanStartAt *time.Time `json:"plan_start_at,omitempty"`
	PlanEndAt   *time.Time `json:"plan_end_at,omitempty"`
	OutboundAt  *time.Time `json:"outbound_at,omitempty"`
	ReturnAt    *time.Time `json:"return_at,omitempty"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
}

// NewContainer 创建转运箱。
func NewContainer(id, code string, now time.Time) (*Container, error) {
	if id == "" || code == "" {
		return nil, NewDomainError("INVALID_INPUT", "id and code are required", nil, ErrInvalidInput)
	}
	return &Container{
		ID:        id,
		Code:      code,
		Status:    StatusDraft,
		Version:   1,
		CreatedAt: now,
		UpdatedAt: now,
	}, nil
}

// BindLogger 绑定温度记录仪。
func (c *Container) BindLogger(loggerID string, now time.Time) error {
	if c.LoggerID != "" {
		return NewDomainError("LOGGER_ALREADY_BOUND", "logger already bound", nil, ErrConstraintViolation)
	}
	if !c.Status.CanTransitionTo(StatusBound, ContainerStatusTransitions) {
		return NewDomainError("INVALID_TRANSITION", "container cannot be bound in its current state", map[string]interface{}{
			"from": c.Status,
			"to":   StatusBound,
		}, ErrInvalidTransition)
	}
	c.LoggerID = loggerID
	c.Status = StatusBound
	c.Version += 2
	c.UpdatedAt = now
	return nil
}

// Transition 执行状态迁移。
func (c *Container) Transition(target Status, now time.Time) error {
	if !c.Status.CanTransitionTo(target, ContainerStatusTransitions) {
		return NewDomainError("INVALID_TRANSITION", "invalid container transition", map[string]interface{}{"from": c.Status, "to": target}, ErrInvalidTransition)
	}
	if target == StatusOutbound || target == StatusInTransit {
		if c.LoggerID == "" {
			return NewDomainError("LOGGER_MISSING", "container must have a bound logger before outbound", nil, ErrConstraintViolation)
		}
	}
	c.Status = target
	c.Version++
	c.UpdatedAt = now
	return nil
}

func (c *Container) Clone() *Container {
	cp := *c
	return &cp
}

func (c *Container) VersionContext() map[string]interface{} {
	return map[string]interface{}{
		"container_id": c.ID,
		"status": c.Status,
		"version": c.Version,
		"updated_at": c.UpdatedAt,
	}
}
