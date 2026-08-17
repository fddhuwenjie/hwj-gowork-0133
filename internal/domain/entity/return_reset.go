package entity

import "time"

type ResetStatus string

const (
	ResetPending   ResetStatus = "PENDING"
	ResetScanning  ResetStatus = "SCANNING"
	ResetCompleted ResetStatus = "COMPLETED"
	ResetFailed    ResetStatus = "FAILED"
)

type ReturnReset struct {
	ID             int64       `json:"id"`
	ResetNo        string      `json:"reset_no"`
	TransportBoxID int64       `json:"transport_box_id"`
	BoxBarcode     string      `json:"box_barcode"`
	Status         ResetStatus `json:"status"`
	ResetAt        *time.Time  `json:"reset_at,omitempty"`
	Operator       string      `json:"operator,omitempty"`
	CreatedAt      time.Time   `json:"created_at"`
}
