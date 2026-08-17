package entity

import "time"

type TubeStatus string

const (
	TubeInStorage   TubeStatus = "IN_STORAGE"
	TubeInTransit   TubeStatus = "IN_TRANSIT"
	TubeReturned    TubeStatus = "RETURNED"
	TubeDisposed    TubeStatus = "DISPOSED"
	TubeLost        TubeStatus = "LOST"
)

type Tube struct {
	ID         int64      `json:"id"`
	Barcode    string     `json:"barcode"`
	BoxID      int64      `json:"box_id"`
	SampleName string     `json:"sample_name"`
	VolumeMl   float64    `json:"volume_ml"`
	Status     TubeStatus `json:"status"`
	CreatedAt  time.Time  `json:"created_at"`
	UpdatedAt  time.Time  `json:"updated_at"`
}
