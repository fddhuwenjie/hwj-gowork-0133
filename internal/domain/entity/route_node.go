package entity

import "time"

type RouteNodeStatus string

const (
	RoutePending   RouteNodeStatus = "PENDING"
	RouteArrived   RouteNodeStatus = "ARRIVED"
	RouteDeparted  RouteNodeStatus = "DEPARTED"
	RouteSkipped   RouteNodeStatus = "SKIPPED"
)

type RouteNode struct {
	ID              int64           `json:"id"`
	TransportBoxID  int64           `json:"transport_box_id"`
	Sequence        int             `json:"sequence"`
	Location        string          `json:"location"`
	ArrivalDeadline *time.Time      `json:"arrival_deadline,omitempty"`
	Status          RouteNodeStatus `json:"status"`
}
