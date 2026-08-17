package entity

import "time"

type CalibrationCert struct {
	ID           int64     `json:"id"`
	CertNo       string    `json:"cert_no"`
	DeviceSerial string    `json:"device_serial"`
	CalibratedAt time.Time `json:"calibrated_at"`
	ExpiresAt    time.Time `json:"expires_at"`
	CreatedAt    time.Time `json:"created_at"`
}
