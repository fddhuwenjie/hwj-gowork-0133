package entity

import "time"

type DisposalStatus string

const (
	DisposalOpen     DisposalStatus = "OPEN"
	DisposalApproved DisposalStatus = "APPROVED"
	DisposalRejected DisposalStatus = "REJECTED"
	DisposalClosed   DisposalStatus = "CLOSED"
)

type OvertempDisposal struct {
	ID                  int64          `json:"id"`
	DisposalNo          string         `json:"disposal_no"`
	TransportBoxID      int64          `json:"transport_box_id"`
	TemperatureLoggerID int64          `json:"temperature_logger_id"`
	OccurredAt          time.Time      `json:"occurred_at"`
	Temp                float64        `json:"temp"`
	DisposalAction      string         `json:"disposal_action"`
	Status              DisposalStatus `json:"status"`
	CreatedAt           time.Time      `json:"created_at"`
}
