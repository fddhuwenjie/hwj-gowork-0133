package entity

import "time"

type LoggerStatus string

const (
	LoggerAvailable   LoggerStatus = "AVAILABLE"
	LoggerBound       LoggerStatus = "BOUND"
	LoggerInUse       LoggerStatus = "IN_USE"
	LoggerCalibration LoggerStatus = "CALIBRATION"
	LoggerDisabled    LoggerStatus = "DISABLED"
)

type TemperatureLogger struct {
	ID                 int64        `json:"id"`
	SerialNumber       string       `json:"serial_number"`
	CalibrationCertID  *int64       `json:"calibration_cert_id,omitempty"`
	MinTemp            float64      `json:"min_temp"`
	MaxTemp            float64      `json:"max_temp"`
	Status             LoggerStatus `json:"status"`
	CreatedAt          time.Time    `json:"created_at"`
}
