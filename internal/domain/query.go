package domain

import "time"

// TemperatureViolationStat 近30天温度超限统计结果。
type TemperatureViolationStat struct {
	ContainerID string    `json:"container_id"`
	ViolationCount int    `json:"violation_count"`
	TubeCount      int    `json:"tube_count"`
	FirstViolation time.Time `json:"first_violation"`
	LastViolation  time.Time `json:"last_violation"`
}

// OverdueContainer 超时未回库转运箱。
type OverdueContainer struct {
	ContainerID   string     `json:"container_id"`
	Code          string     `json:"code"`
	Status        Status     `json:"status"`
	PlanEndAt     *time.Time `json:"plan_end_at"`
	OverdueSince  time.Time  `json:"overdue_since"`
	TubeCount     int        `json:"tube_count"`
}
