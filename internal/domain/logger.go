package domain

import (
	"time"
)

// Logger 温度记录仪实体。
type Logger struct {
	ID        string    `json:"id"`
	Serial    string    `json:"serial"`
	Status    Status    `json:"status"`
	Version   int       `json:"version"`
	MinTemp   float64   `json:"min_temp"`
	MaxTemp   float64   `json:"max_temp"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// NewLogger 创建温度记录仪，指定温度阈值。
func NewLogger(id, serial string, minTemp, maxTemp float64, now time.Time) (*Logger, error) {
	if id == "" || serial == "" || minTemp >= maxTemp {
		return nil, NewDomainError("INVALID_INPUT", "invalid logger parameters", nil, ErrInvalidInput)
	}
	return &Logger{
		ID:        id,
		Serial:    serial,
		Status:    StatusDraft,
		Version:   1,
		MinTemp:   minTemp,
		MaxTemp:   maxTemp,
		CreatedAt: now,
		UpdatedAt: now,
	}, nil
}

// RecordTemperature 采集温度，若超出阈值返回温度违规错误。
func (l *Logger) RecordTemperature(temp float64, now time.Time) error {
	if temp < l.MinTemp || temp > l.MaxTemp {
		return NewDomainError("TEMPERATURE_VIOLATION", "temperature outside allowed range", map[string]interface{}{
			"recorded": temp,
			"min":      l.MinTemp,
			"max":      l.MaxTemp,
		}, ErrTemperatureViolation)
	}
	l.Version++
	l.UpdatedAt = now
	return nil
}

// Transition 执行状态迁移。
func (l *Logger) Transition(target Status, now time.Time) error {
	if !l.Status.CanTransitionTo(target, LoggerStatusTransitions) {
		return NewDomainError("INVALID_TRANSITION", "invalid logger transition", map[string]interface{}{"from": l.Status, "to": target}, ErrInvalidTransition)
	}
	l.Status = target
	l.Version++
	l.UpdatedAt = now
	return nil
}

func (l *Logger) Clone() *Logger {
	cp := *l
	return &cp
}
