package entity

import "time"

type InsulationBatch struct {
	ID           int64     `json:"id"`
	BatchNo      string    `json:"batch_no"`
	MaterialType string    `json:"material_type"`
	ExpiryDate   time.Time `json:"expiry_date"`
	CreatedAt    time.Time `json:"created_at"`
}
