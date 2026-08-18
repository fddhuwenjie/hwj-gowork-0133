package repository

import (
	"context"
	"database/sql"
	"time"

	"cryotransfer/internal/domain"
)

// Transaction 表示一个数据库事务。
type Transaction = interface {
	Commit() error
	Rollback() error
}

// BoxRepository 冻存盒仓储接口。
type BoxRepository interface {
	Create(ctx context.Context, tx Transaction, box *domain.Box) error
	GetByID(ctx context.Context, tx Transaction, id string) (*domain.Box, error)
	GetByBarcode(ctx context.Context, tx Transaction, barcode string) (*domain.Box, error)
	Update(ctx context.Context, tx Transaction, box *domain.Box) error
	List(ctx context.Context, tx Transaction, filter map[string]interface{}, limit, offset int) ([]*domain.Box, error)
}

// TubeRepository 样本管仓储接口。
type TubeRepository interface {
	Create(ctx context.Context, tx Transaction, tube *domain.Tube) error
	GetByID(ctx context.Context, tx Transaction, id string) (*domain.Tube, error)
	Update(ctx context.Context, tx Transaction, tube *domain.Tube) error
	ListByBoxID(ctx context.Context, tx Transaction, boxID string) ([]*domain.Tube, error)
	ListByContainerID(ctx context.Context, tx Transaction, containerID string) ([]*domain.Tube, error)
}

// ContainerRepository 转运箱仓储接口。
type ContainerRepository interface {
	Create(ctx context.Context, tx Transaction, container *domain.Container) error
	GetByID(ctx context.Context, tx Transaction, id string) (*domain.Container, error)
	Update(ctx context.Context, tx Transaction, container *domain.Container) error
	List(ctx context.Context, tx Transaction, filter map[string]interface{}, limit, offset int) ([]*domain.Container, error)
}

// LoggerRepository 温度记录仪仓储接口。
type LoggerRepository interface {
	Create(ctx context.Context, tx Transaction, logger *domain.Logger) error
	GetByID(ctx context.Context, tx Transaction, id string) (*domain.Logger, error)
	Update(ctx context.Context, tx Transaction, logger *domain.Logger) error
	List(ctx context.Context, tx Transaction, status domain.Status, limit, offset int) ([]*domain.Logger, error)
}

// HandoverRepository 交接单仓储接口。
type HandoverRepository interface {
	Create(ctx context.Context, tx Transaction, handover *domain.Handover) error
	GetByID(ctx context.Context, tx Transaction, id string) (*domain.Handover, error)
	Update(ctx context.Context, tx Transaction, handover *domain.Handover) error
	ListByContainerID(ctx context.Context, tx Transaction, containerID string) ([]*domain.Handover, error)
}

// TemperatureReadingRepository 温度采集记录仓储。
type TemperatureReadingRepository interface {
	Create(ctx context.Context, tx Transaction, reading *domain.TemperatureReading) error
	ListByContainer(ctx context.Context, tx Transaction, containerID string) ([]*domain.TemperatureReading, error)
	ListViolationsSince(ctx context.Context, tx Transaction, since time.Time) ([]*domain.TemperatureReading, error)
	GetViolationStats(ctx context.Context, tx Transaction, since time.Time, limit, offset int) ([]*domain.TemperatureViolationStat, error)
}

// IdempotencyRepository 幂等记录仓储。
type IdempotencyRepository interface {
	Create(ctx context.Context, tx Transaction, record *domain.IdempotencyRecord) error
	Get(ctx context.Context, tx Transaction, key string) (*domain.IdempotencyRecord, error)
}

// AuditLogRepository 审计日志仓储。
type AuditLogRepository interface {
	Create(ctx context.Context, tx Transaction, log *domain.AuditLog) error
	List(ctx context.Context, tx Transaction, filter map[string]interface{}, limit, offset int) ([]*domain.AuditLog, error)
}

// BackgroundTaskRepository 后台任务仓储。
type BackgroundTaskRepository interface {
	Create(ctx context.Context, tx Transaction, task *domain.BackgroundTask) error
	GetByID(ctx context.Context, tx Transaction, id int64) (*domain.BackgroundTask, error)
	Update(ctx context.Context, tx Transaction, task *domain.BackgroundTask) error
	ListPending(ctx context.Context, tx Transaction, now time.Time, limit int) ([]*domain.BackgroundTask, error)
}

// StatusHistoryRepository 状态变更历史仓储（可选，用于审计查询）。
type StatusHistoryRepository interface {
	Create(ctx context.Context, tx Transaction, event *domain.DomainEvent) error
	ListByObject(ctx context.Context, tx Transaction, objectType, objectID string) ([]*domain.DomainEvent, error)
}

// Repository 聚合 SQLite 实现实际提供的仓储方法，避免不同实体的同名方法互相冲突。
type Repository interface {
	BeginTx(ctx context.Context) (Transaction, error)
	CreateBox(ctx context.Context, tx Transaction, box *domain.Box) error
	GetBoxByID(ctx context.Context, tx Transaction, id string) (*domain.Box, error)
	GetBoxByBarcode(ctx context.Context, tx Transaction, barcode string) (*domain.Box, error)
	UpdateBox(ctx context.Context, tx Transaction, box *domain.Box) error
	ListBoxes(ctx context.Context, tx Transaction, filter map[string]interface{}, limit, offset int) ([]*domain.Box, error)
	ListBoxesByContainerID(ctx context.Context, tx Transaction, containerID string) ([]*domain.Box, error)
	CreateTube(ctx context.Context, tx Transaction, tube *domain.Tube) error
	GetTubeByID(ctx context.Context, tx Transaction, id string) (*domain.Tube, error)
	UpdateTube(ctx context.Context, tx Transaction, tube *domain.Tube) error
	ListTubesByBoxID(ctx context.Context, tx Transaction, boxID string) ([]*domain.Tube, error)
	ListTubesByContainerID(ctx context.Context, tx Transaction, containerID string) ([]*domain.Tube, error)
	CreateContainer(ctx context.Context, tx Transaction, container *domain.Container) error
	GetContainerByID(ctx context.Context, tx Transaction, id string) (*domain.Container, error)
	UpdateContainer(ctx context.Context, tx Transaction, container *domain.Container) error
	ListContainers(ctx context.Context, tx Transaction, filter map[string]interface{}, limit, offset int) ([]*domain.Container, error)
	AddContainerBox(ctx context.Context, tx *sql.Tx, containerID, boxID string) error
	ContainerHasBox(ctx context.Context, tx Transaction, containerID, boxID string) (bool, error)
	CreateLogger(ctx context.Context, tx Transaction, logger *domain.Logger) error
	GetLoggerByID(ctx context.Context, tx Transaction, id string) (*domain.Logger, error)
	UpdateLogger(ctx context.Context, tx Transaction, logger *domain.Logger) error
	ListLoggers(ctx context.Context, tx Transaction, status domain.Status, limit, offset int) ([]*domain.Logger, error)
	CreateHandover(ctx context.Context, tx Transaction, handover *domain.Handover) error
	GetHandoverByID(ctx context.Context, tx Transaction, id string) (*domain.Handover, error)
	UpdateHandover(ctx context.Context, tx Transaction, handover *domain.Handover) error
	ListHandoversByContainerID(ctx context.Context, tx Transaction, containerID string) ([]*domain.Handover, error)
	CreateTemperatureReading(ctx context.Context, tx Transaction, reading *domain.TemperatureReading) error
	ListTemperatureReadingsByContainer(ctx context.Context, tx Transaction, containerID string) ([]*domain.TemperatureReading, error)
	ListTemperatureViolationsSince(ctx context.Context, tx Transaction, since time.Time) ([]*domain.TemperatureReading, error)
	GetTemperatureViolationStats(ctx context.Context, tx Transaction, since time.Time, limit, offset int) ([]*domain.TemperatureViolationStat, error)
	CreateIdempotencyRecord(ctx context.Context, tx Transaction, record *domain.IdempotencyRecord) error
	GetIdempotencyRecord(ctx context.Context, tx Transaction, key string) (*domain.IdempotencyRecord, error)
	CreateAuditLog(ctx context.Context, tx Transaction, log *domain.AuditLog) error
	ListAuditLogs(ctx context.Context, tx Transaction, filter map[string]interface{}, limit, offset int) ([]*domain.AuditLog, error)
	CreateBackgroundTask(ctx context.Context, tx Transaction, task *domain.BackgroundTask) error
	GetBackgroundTaskByID(ctx context.Context, tx Transaction, id int64) (*domain.BackgroundTask, error)
	UpdateBackgroundTask(ctx context.Context, tx Transaction, task *domain.BackgroundTask) error
	ListPendingBackgroundTasks(ctx context.Context, tx Transaction, now time.Time, limit int) ([]*domain.BackgroundTask, error)
	CreateStatusHistory(ctx context.Context, tx Transaction, event *domain.DomainEvent) error
	ListStatusHistoryByObject(ctx context.Context, tx Transaction, objectType, objectID string) ([]*domain.DomainEvent, error)
}
