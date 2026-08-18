package domain

import "time"

// IdempotencyRecord 记录幂等键，防止重复请求。
type IdempotencyRecord struct {
	Key        string    `json:"key"`
	ObjectType string    `json:"object_type"`
	ObjectID   string    `json:"object_id"`
	Action     string    `json:"action"`
	Result     string    `json:"result,omitempty"`
	CreatedAt  time.Time `json:"created_at"`
}
