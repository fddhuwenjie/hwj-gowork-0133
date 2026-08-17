package sqlite

import (
	"database/sql"

	"cryotransfer/internal/repository"
)

func NewRepositories(db *sql.DB) *repository.Repositories {
	return &repository.Repositories{
		Box:               &BoxRepo{db: db},
		Tube:              &TubeRepo{db: db},
		TransportBox:      &TransportBoxRepo{db: db},
		Handover:          &HandoverRepo{db: db},
		TemperatureLogger: &TemperatureLoggerRepo{db: db},
		OvertempDisposal:  &OvertempDisposalRepo{db: db},
		ReviewTask:        &ReviewTaskRepo{db: db},
		Audit:             &AuditRepo{db: db},
		BackgroundTask:    &BackgroundTaskRepo{db: db},
	}
}
