package entity

import "time"

type TransportStatus string

const (
	TransportPlanned      TransportStatus = "PLANNED"
	TransportPrecooling   TransportStatus = "PRECOOLING"
	TransportReady        TransportStatus = "READY"
	TransportOutbound     TransportStatus = "OUTBOUND"
	TransportInTransit    TransportStatus = "IN_TRANSIT"
	TransportDelivered    TransportStatus = "DELIVERED"
	TransportReturning    TransportStatus = "RETURNING"
	TransportReturned     TransportStatus = "RETURNED"
	TransportAborted      TransportStatus = "ABORTED"
)

type TransportBox struct {
	ID                  int64           `json:"id"`
	Barcode             string          `json:"barcode"`
	Status              TransportStatus `json:"status"`
	RoutePlan           string          `json:"route_plan"`
	PlannedDurationMin  int             `json:"planned_duration_min"`
	ScheduledStart      *time.Time      `json:"scheduled_start,omitempty"`
	ActualStart         *time.Time      `json:"actual_start,omitempty"`
	ActualEnd           *time.Time      `json:"actual_end,omitempty"`
	CurrentNodeIndex    int             `json:"current_node_index"`
	BoxIDs              []int64         `json:"box_ids"`
	CreatedAt           time.Time       `json:"created_at"`
	UpdatedAt           time.Time       `json:"updated_at"`
}
