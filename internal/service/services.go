package service

import (
	"database/sql"

	"cryotransfer/internal/repository"
)

type Services struct {
	Repos *repository.Repositories
	DB    *sql.DB

	Box         *BoxService
	Tube        *TubeService
	Transport   *TransportService
	Handover    *HandoverService
	Temperature *TemperatureService
	Review      *ReviewService
	Audit       *AuditService
}

func NewServices(repos *repository.Repositories, db *sql.DB) *Services {
	return &Services{
		Repos:       repos,
		DB:          db,
		Box:         NewBoxService(repos),
		Tube:        NewTubeService(repos),
		Transport:   NewTransportService(repos, db),
		Handover:    NewHandoverService(repos),
		Temperature: NewTemperatureService(repos),
		Review:      NewReviewService(repos),
		Audit:       NewAuditService(repos),
	}
}
