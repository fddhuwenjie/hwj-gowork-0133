package domain

import (
	"time"
)

// Tube 样本管实体。
type Tube struct {
	ID        string    `json:"id"`
	BoxID     string    `json:"box_id"`
	Barcode   string    `json:"barcode"`
	SampleType string   `json:"sample_type"`
	Status    Status    `json:"status"`
	Version   int       `json:"version"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// NewTube 创建样本管，必须属于一个冻存盒。
func NewTube(id, boxID, barcode, sampleType string, now time.Time) (*Tube, error) {
	if id == "" || boxID == "" || barcode == "" || sampleType == "" {
		return nil, NewDomainError("INVALID_INPUT", "id, box_id, barcode, sample_type are required", nil, ErrInvalidInput)
	}
	return &Tube{
		ID:         id,
		BoxID:      boxID,
		Barcode:    barcode,
		SampleType: sampleType,
		Status:     StatusDraft,
		Version:    1,
		CreatedAt:  now,
		UpdatedAt:  now,
	}, nil
}

// Transition 执行状态迁移。
func (t *Tube) Transition(target Status, now time.Time) error {
	if !t.Status.CanTransitionTo(target, TubeStatusTransitions) {
		return NewDomainError("INVALID_TRANSITION", "invalid tube transition", map[string]interface{}{"from": t.Status, "to": target}, ErrInvalidTransition)
	}
	t.Status = target
	t.Version++
	t.UpdatedAt = now
	return nil
}

func (t *Tube) Clone() *Tube {
	cp := *t
	return &cp
}
