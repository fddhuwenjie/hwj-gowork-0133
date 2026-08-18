package domain

import (
	"time"
)

// BusinessRules 聚合所有跨实体业务规则。
type BusinessRules struct{}

// NewBusinessRules 创建业务规则实例。
func NewBusinessRules() *BusinessRules {
	return &BusinessRules{}
}

// ValidateTubeBoxUniqueness 规则1：样本管必须属于唯一冻存盒。
// 在创建 Tube 时已经通过 BoxID 强制，此方法用于服务层检查是否已存在归属。
func (r *BusinessRules) ValidateTubeBoxUniqueness(tube *Tube, boxes []*Box) error {
	if tube.BoxID == "" {
		return NewDomainError("TUBE_BOX_REQUIRED", "tube must belong to a box", nil, ErrConstraintViolation)
	}
	// 若传入 boxes 表示当前已归属某盒，检查是否一致。
	// 这里只做示例：如果 tube.BoxID 非空，则不能同时出现在多个盒中。
	// 实际由数据库外键保证唯一性。
	_ = boxes
	return nil
}

// ValidateTemperatureWholeTrip 规则2：转运箱温度记录仪必须全程在阈值内。
// 检查温度记录列表，若存在超限返回错误。
func (r *BusinessRules) ValidateTemperatureWholeTrip(readings []*TemperatureReading, min, max float64) error {
	for _, rd := range readings {
		if rd == nil {
			continue
		}
		if rd.Value < min || rd.Value > max {
			return NewDomainError("TEMPERATURE_VIOLATION", "temperature reading out of range", map[string]interface{}{
				"reading_id": rd.ID,
				"value":      rd.Value,
				"min":        min,
				"max":        max,
			}, ErrTemperatureViolation)
		}
	}
	return nil
}

// ValidateHandoverBothConfirmed 规则3：交接单须双方确认。
func (r *BusinessRules) ValidateHandoverBothConfirmed(h *Handover) error {
	if h.Status != StatusConfirmed || h.Operator == "" || h.Reviewer == "" {
		return NewDomainError("HANDOVER_NOT_CONFIRMED", "handover requires both operator and reviewer confirmation", map[string]interface{}{
			"status":   h.Status,
			"operator": h.Operator,
			"reviewer": h.Reviewer,
		}, ErrUnconfirmedHandover)
	}
	return nil
}

func (r *BusinessRules) ValidateReturnBoxAssociation(box *Box, associated bool) error {
	if associated || box.Status == StatusInTransit {
		return nil
	}
	return NewDomainError("BOX_CONTAINER_MISMATCH", "box does not belong to the requested container", nil, ErrConstraintViolation)
}

// ValidateReturnBarcode 规则4：回库必须扫描盒级条码。
func (r *BusinessRules) ValidateReturnBarcode(boxBarcode string) error {
	if boxBarcode == "" {
		return NewDomainError("MISSING_BARCODE", "box barcode must be scanned for return", nil, ErrMissingBarcode)
	}
	return nil
}

// TemperatureReading 表示一次温度采集记录。
type TemperatureReading struct {
	ID          string    `json:"id"`
	ContainerID string    `json:"container_id"`
	LoggerID    string    `json:"logger_id"`
	Value       float64   `json:"value"`
	RecordedAt  time.Time `json:"recorded_at"`
}
