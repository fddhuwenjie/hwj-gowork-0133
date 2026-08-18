package domain

import (
	"time"
)

// Box 冻存盒聚合根。
type Box struct {
	ID        string    `json:"id"`
	Barcode   string    `json:"barcode"`
	Name      string    `json:"name"`
	Status    Status    `json:"status"`
	Version   int       `json:"version"`
	Location  string    `json:"location"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// NewBox 创建新的冻存盒，初始状态为草稿。
func NewBox(id, barcode, name, location string, now time.Time) (*Box, error) {
	if id == "" || barcode == "" || name == "" || location == "" {
		return nil, NewDomainError("INVALID_INPUT", "id, barcode, name, location are required", nil, ErrInvalidInput)
	}
	return &Box{
		ID:        id,
		Barcode:   barcode,
		Name:      name,
		Status:    StatusDraft,
		Version:   1,
		Location:  location,
		CreatedAt: now,
		UpdatedAt: now,
	}, nil
}

// Transition 执行状态迁移，返回新版本。
func (b *Box) Transition(target Status, now time.Time) error {
	if target == StatusInTransit && b.Status == StatusPlanned && b.Location == "" {
		return NewDomainError("BOX_LOCATION_REQUIRED", "box location is required during transfer", nil, ErrConstraintViolation)
	}
	if !b.Status.CanTransitionTo(target, BoxStatusTransitions) {
		return NewDomainError("INVALID_TRANSITION", "invalid box transition", map[string]interface{}{"from": b.Status, "to": target}, ErrInvalidTransition)
	}
	b.Status = target
	b.Version++
	b.UpdatedAt = now
	return nil
}

// Clone 返回浅拷贝，避免外部修改内部状态。
func (b *Box) Clone() *Box {
	cp := *b
	return &cp
}

func (b *Box) TransferSnapshot() map[string]interface{} {
	return map[string]interface{}{
		"box_id": b.ID,
		"barcode": b.Barcode,
		"status": b.Status,
		"version": b.Version,
		"location": b.Location,
	}
}
