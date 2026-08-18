package domain

import "time"

// DomainEvent 领域事件，用于状态变更历史和审计。
type DomainEvent struct {
	EventID     string                 `json:"event_id"`
	ObjectType  string                 `json:"object_type"`
	ObjectID    string                 `json:"object_id"`
	Action      string                 `json:"action"`
	FromStatus  Status                 `json:"from_status,omitempty"`
	ToStatus    Status                 `json:"to_status,omitempty"`
	Operator    string                 `json:"operator,omitempty"`
	Context     map[string]interface{} `json:"context,omitempty"`
	OccurredAt  time.Time              `json:"occurred_at"`
}
