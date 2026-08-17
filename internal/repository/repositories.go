package repository

import (
	"context"
	"time"

	"cryotransfer/internal/domain/entity"
)

type BoxRepository interface {
	Create(ctx context.Context, box *entity.Box) (int64, error)
	GetByID(ctx context.Context, id int64) (*entity.Box, error)
	GetByBarcode(ctx context.Context, barcode string) (*entity.Box, error)
	List(ctx context.Context, page, pageSize int) ([]entity.Box, int, error)
	UpdatePosition(ctx context.Context, id int64, position string) error
	Delete(ctx context.Context, id int64) error
}

type TubeRepository interface {
	Create(ctx context.Context, tube *entity.Tube) (int64, error)
	GetByBarcode(ctx context.Context, barcode string) (*entity.Tube, error)
	GetByID(ctx context.Context, id int64) (*entity.Tube, error)
	ListByBox(ctx context.Context, boxID int64) ([]entity.Tube, error)
	UpdateStatus(ctx context.Context, id int64, status entity.TubeStatus) error
}

type TransportBoxRepository interface {
	Create(ctx context.Context, tb *entity.TransportBox, boxIDsJSON string) (int64, error)
	GetByID(ctx context.Context, id int64) (*entity.TransportBox, error)
	List(ctx context.Context, page, pageSize int) ([]entity.TransportBox, int, error)
	UpdateStatus(ctx context.Context, id int64, status entity.TransportStatus) error
	BindLogger(ctx context.Context, transportID, loggerID int64) error
}

type HandoverRepository interface {
	Create(ctx context.Context, hs *entity.HandoverSheet) (int64, error)
	GetByID(ctx context.Context, id int64) (*entity.HandoverSheet, error)
	Confirm(ctx context.Context, id int64, fromSig, toSig string, at time.Time) error
}

type TemperatureLoggerRepository interface {
	Create(ctx context.Context, logger *entity.TemperatureLogger) (int64, error)
	GetByID(ctx context.Context, id int64) (*entity.TemperatureLogger, error)
	GetBySerial(ctx context.Context, serial string) (*entity.TemperatureLogger, error)
	List(ctx context.Context, page, pageSize int) ([]entity.TemperatureLogger, int, error)
}

type OvertempDisposalRepository interface {
	Create(ctx context.Context, d *entity.OvertempDisposal) (int64, error)
	ListByTransport(ctx context.Context, transportBoxID int64) ([]entity.OvertempDisposal, error)
}

type ReviewTaskRepository interface {
	Create(ctx context.Context, task *entity.ReviewTask) (int64, error)
	Complete(ctx context.Context, id int64, at time.Time) error
}

type AuditRepository interface {
	Create(ctx context.Context, log *entity.AuditLog) error
	List(ctx context.Context, entityType string, page, pageSize int) ([]entity.AuditLog, int, error)
}

type BackgroundTaskRepository interface {
	Create(ctx context.Context, task *entity.BackgroundTask) (int64, error)
	ListPending(ctx context.Context, limit int) ([]entity.BackgroundTask, error)
	MarkRunning(ctx context.Context, id int64) error
	RecordAttempt(ctx context.Context, id int64, errMsg string, next time.Time) error
	MarkSuccess(ctx context.Context, id int64) error
	MarkFailed(ctx context.Context, id int64, reason string) error
}

type Repositories struct {
	Box               BoxRepository
	Tube              TubeRepository
	TransportBox      TransportBoxRepository
	Handover          HandoverRepository
	TemperatureLogger TemperatureLoggerRepository
	OvertempDisposal  OvertempDisposalRepository
	ReviewTask        ReviewTaskRepository
	Audit             AuditRepository
	BackgroundTask    BackgroundTaskRepository
}
