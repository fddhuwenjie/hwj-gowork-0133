package entity

import "time"

type HandoverStatus string

const (
	HandoverDraft     HandoverStatus = "DRAFT"
	HandoverPending   HandoverStatus = "PENDING"
	HandoverConfirmed HandoverStatus = "CONFIRMED"
	HandoverRejected  HandoverStatus = "REJECTED"
)

type HandoverSheet struct {
	ID             int64          `json:"id"`
	SheetNo        string         `json:"sheet_no"`
	TransportBoxID int64          `json:"transport_box_id"`
	FromParty      string         `json:"from_party"`
	ToParty        string         `json:"to_party"`
	Status         HandoverStatus `json:"status"`
	HandedAt       *time.Time     `json:"handed_at,omitempty"`
	ReceivedAt     *time.Time     `json:"received_at,omitempty"`
	FromSignature  string         `json:"from_signature,omitempty"`
	ToSignature    string         `json:"to_signature,omitempty"`
	CreatedAt      time.Time      `json:"created_at"`
}
