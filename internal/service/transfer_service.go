package service

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"time"

	"cryotransfer/internal/audit"
	"cryotransfer/internal/domain"
	"cryotransfer/internal/logging"
	"cryotransfer/internal/repository"
)

// TransferService 应用服务编排。
type TransferService struct {
	repo   repository.Repository
	audit  *audit.Service
	logger *logging.Logger
	rules  *domain.BusinessRules
}

// NewTransferService 创建服务实例。
func NewTransferService(repo repository.Repository, auditSvc *audit.Service, logger *logging.Logger) *TransferService {
	return &TransferService{
		repo:   repo,
		audit:  auditSvc,
		logger: logger,
		rules:  domain.NewBusinessRules(),
	}
}

// CreateBox 创建冻存盒。
func (s *TransferService) CreateBox(ctx context.Context, input BoxInput) (*domain.Box, error) {
	now := time.Now().UTC()
	box, err := domain.NewBox(input.ID, input.Barcode, input.Name, input.Location, now)
	if err != nil {
		return nil, err
	}
	tx, err := s.repo.BeginTx(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	if err := s.repo.CreateBox(ctx, tx, box); err != nil {
		return nil, err
	}
	// 审计
	auditLog := &domain.AuditLog{ObjectType: "box", ObjectID: box.ID, Action: "create", Operator: input.Operator, OccurredAt: now}
	if err := s.repo.CreateAuditLog(ctx, tx, auditLog); err != nil {
		return nil, err
	}
	// 状态历史
	event := &domain.DomainEvent{EventID: newID(), ObjectType: "box", ObjectID: box.ID, Action: "create", ToStatus: box.Status, Operator: input.Operator, OccurredAt: now}
	if err := s.repo.CreateStatusHistory(ctx, tx, event); err != nil {
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return box, nil
}

// CreateLogger 登记可绑定的温度记录仪。
func (s *TransferService) CreateLogger(ctx context.Context, input LoggerInput) (*domain.Logger, error) {
	now := time.Now().UTC()
	logger, err := domain.NewLogger(input.ID, input.Serial, input.MinTemp, input.MaxTemp, now)
	if err != nil {
		return nil, err
	}
	tx, err := s.repo.BeginTx(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	if err := s.repo.CreateLogger(ctx, tx, logger); err != nil {
		return nil, err
	}
	if err := s.writeAudit(ctx, tx, "logger", logger.ID, "create", input.Operator, now, map[string]interface{}{"serial": logger.Serial}); err != nil {
		return nil, err
	}
	if err := s.writeStatusHistory(ctx, tx, "logger", logger.ID, "create", "", logger.Status, input.Operator, now, nil); err != nil {
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return logger, nil
}

// RegisterSample 样本入库登记，即创建样本管。
func (s *TransferService) RegisterSample(ctx context.Context, input TubeInput) (*domain.Tube, error) {
	now := time.Now().UTC()
	// 检查盒存在且状态允许
	tx, err := s.repo.BeginTx(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	box, err := s.repo.GetBoxByID(ctx, tx, input.BoxID)
	if err != nil {
		return nil, err
	}
	if box.Status != domain.StatusDraft && box.Status != domain.StatusStored {
		return nil, domain.NewDomainError("BOX_NOT_READY", "box is not in proper state for registration", map[string]interface{}{"status": box.Status}, domain.ErrInvalidTransition)
	}
	tube, err := domain.NewTube(input.ID, input.BoxID, input.Barcode, input.SampleType, now)
	if err != nil {
		return nil, err
	}
	if err := s.repo.CreateTube(ctx, tx, tube); err != nil {
		return nil, err
	}
	// 审计 & 历史
	auditLog := &domain.AuditLog{ObjectType: "tube", ObjectID: tube.ID, Action: "register", Operator: input.Operator, OccurredAt: now}
	if err := s.repo.CreateAuditLog(ctx, tx, auditLog); err != nil {
		return nil, err
	}
	event := &domain.DomainEvent{EventID: newID(), ObjectType: "tube", ObjectID: tube.ID, Action: "register", ToStatus: tube.Status, Operator: input.Operator, OccurredAt: now}
	if err := s.repo.CreateStatusHistory(ctx, tx, event); err != nil {
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return tube, nil
}

// LocateBox 冻存盒定位：将盒状态从 Stored 转为 Located。
func (s *TransferService) LocateBox(ctx context.Context, boxID, operator string) (*domain.Box, error) {
	now := time.Now().UTC()
	tx, err := s.repo.BeginTx(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	box, err := s.repo.GetBoxByID(ctx, tx, boxID)
	if err != nil {
		return nil, err
	}
	if err := box.Transition(domain.StatusLocated, now); err != nil {
		return nil, err
	}
	if err := s.repo.UpdateBox(ctx, tx, box); err != nil {
		return nil, err
	}
	// 同时将盒内所有样本管状态推进到 Located
	tubes, err := s.repo.ListTubesByBoxID(ctx, tx, boxID)
	if err != nil {
		return nil, err
	}
	for _, t := range tubes {
		if err := t.Transition(domain.StatusLocated, now); err != nil {
			return nil, err
		}
		if err := s.repo.UpdateTube(ctx, tx, t); err != nil {
			return nil, err
		}
	}
	if err := s.writeAudit(ctx, tx, "box", box.ID, "locate", operator, now, map[string]interface{}{"box_status": box.Status}); err != nil {
		return nil, err
	}
	if err := s.writeStatusHistory(ctx, tx, "box", box.ID, "locate", domain.StatusStored, box.Status, operator, now, nil); err != nil {
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return box, nil
}

// CreateTransferPlan 制定转运计划：创建转运箱并关联一些冻存盒。
func (s *TransferService) CreateTransferPlan(ctx context.Context, input PlanInput) (*domain.Container, error) {
	now := time.Now().UTC()
	tx, err := s.repo.BeginTx(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	// 创建转运箱
	container, err := domain.NewContainer(input.ContainerID, input.ContainerCode, now)
	if err != nil {
		return nil, err
	}
	if err := s.repo.CreateContainer(ctx, tx, container); err != nil {
		return nil, err
	}
	// 关联冻存盒
	for _, boxID := range input.BoxIDs {
		box, err := s.repo.GetBoxByID(ctx, tx, boxID)
		if err != nil {
			return nil, err
		}
		if box.Status != domain.StatusLocated {
			return nil, domain.NewDomainError("BOX_NOT_LOCATED", "box must be located before planning", map[string]interface{}{"box_id": boxID, "status": box.Status}, domain.ErrConstraintViolation)
		}
		// 添加关联
		if err := s.repo.AddContainerBox(ctx, tx.(*sql.Tx), container.ID, boxID); err != nil {
			return nil, err
		}
		// 更新盒状态为 Planned
		if err := box.Transition(domain.StatusPlanned, now); err != nil {
			return nil, err
		}
		if err := s.repo.UpdateBox(ctx, tx, box); err != nil {
			return nil, err
		}
		// 更新该盒下样本管状态为 Planned
		tubes, err := s.repo.ListTubesByBoxID(ctx, tx, boxID)
		if err != nil {
			return nil, err
		}
		for _, t := range tubes {
			if err := t.Transition(domain.StatusPlanned, now); err != nil {
				return nil, err
			}
			if err := s.repo.UpdateTube(ctx, tx, t); err != nil {
				return nil, err
			}
		}
	}
	container.PlanStartAt = &input.PlanStartAt
	container.PlanEndAt = &input.PlanEndAt
	if err := container.Transition(domain.StatusPlanned, now); err != nil {
		return nil, err
	}
	if err := s.repo.UpdateContainer(ctx, tx, container); err != nil {
		return nil, err
	}
	if err := s.writeAudit(ctx, tx, "container", container.ID, "plan", input.Operator, now, map[string]interface{}{"box_ids": input.BoxIDs}); err != nil {
		return nil, err
	}
	if err := s.writeStatusHistory(ctx, tx, "container", container.ID, "plan", domain.StatusDraft, container.Status, input.Operator, now, nil); err != nil {
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return container, nil
}

// BindLogger 绑定温度记录仪。
func (s *TransferService) BindLogger(ctx context.Context, containerID, loggerID, operator string) error {
	now := time.Now().UTC()
	tx, err := s.repo.BeginTx(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	container, err := s.repo.GetContainerByID(ctx, tx, containerID)
	if err != nil {
		return err
	}
	logger, err := s.repo.GetLoggerByID(ctx, tx, loggerID)
	if err != nil {
		return err
	}
	if logger.Status != domain.StatusDraft {
		return domain.NewDomainError("LOGGER_NOT_AVAILABLE", "logger is not available for binding", map[string]interface{}{"status": logger.Status}, domain.ErrConstraintViolation)
	}
	fromStatus := container.Status
	if err := container.BindLogger(loggerID, now); err != nil {
		return err
	}
	if err := s.repo.UpdateContainer(ctx, tx, container); err != nil {
		return err
	}
	if err := logger.Transition(domain.StatusBound, now); err != nil {
		return err
	}
	if err := s.repo.UpdateLogger(ctx, tx, logger); err != nil {
		return err
	}
	if err := s.writeAudit(ctx, tx, "container", container.ID, "bind_logger", operator, now, map[string]interface{}{"logger_id": loggerID}); err != nil {
		return err
	}
	if err := s.writeStatusHistory(ctx, tx, "container", container.ID, "bind_logger", fromStatus, domain.StatusBound, operator, now, nil); err != nil {
		return err
	}
	if err := tx.Commit(); err != nil {
		return err
	}
	return nil
}

// CreateHandover 创建交接单。
func (s *TransferService) CreateHandover(ctx context.Context, input HandoverInput) (*domain.Handover, error) {
	now := time.Now().UTC()
	tx, err := s.repo.BeginTx(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	// 检查容器状态
	container, err := s.repo.GetContainerByID(ctx, tx, input.ContainerID)
	if err != nil {
		return nil, err
	}
	if container.Status != domain.StatusBound {
		return nil, domain.NewDomainError("CONTAINER_NOT_BOUND", "container must be bound before handover", map[string]interface{}{"status": container.Status}, domain.ErrConstraintViolation)
	}
	handover, err := domain.NewHandover(input.ID, input.ContainerID, input.Operator, input.Notes, now)
	if err != nil {
		return nil, err
	}
	if err := s.repo.CreateHandover(ctx, tx, handover); err != nil {
		return nil, err
	}
	if err := s.writeAudit(ctx, tx, "handover", handover.ID, "create", input.Operator, now, nil); err != nil {
		return nil, err
	}
	if err := s.writeStatusHistory(ctx, tx, "handover", handover.ID, "create", domain.StatusDraft, handover.Status, input.Operator, now, nil); err != nil {
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return handover, nil
}

// ConfirmHandover 交接单确认（双方确认）。
func (s *TransferService) ConfirmHandover(ctx context.Context, handoverID, reviewer string) (*domain.Handover, error) {
	now := time.Now().UTC()
	tx, err := s.repo.BeginTx(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	handover, err := s.repo.GetHandoverByID(ctx, tx, handoverID)
	if err != nil {
		return nil, err
	}
	if err := handover.SubmitForReview(now); err != nil {
		return nil, err
	}
	if err := s.repo.UpdateHandover(ctx, tx, handover); err != nil {
		return nil, err
	}
	// 模拟第二个确认：直接确认
	if err := handover.Confirm(reviewer, now); err != nil {
		return nil, err
	}
	if err := s.repo.UpdateHandover(ctx, tx, handover); err != nil {
		return nil, err
	}
	if err := s.writeAudit(ctx, tx, "handover", handover.ID, "confirm", reviewer, now, nil); err != nil {
		return nil, err
	}
	if err := s.writeStatusHistory(ctx, tx, "handover", handover.ID, "confirm", domain.StatusPendingReview, domain.StatusConfirmed, reviewer, now, nil); err != nil {
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return handover, nil
}

// OutboundContainer 出库交接。
func (s *TransferService) OutboundContainer(ctx context.Context, containerID, operator string) error {
	now := time.Now().UTC()
	tx, err := s.repo.BeginTx(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	container, err := s.repo.GetContainerByID(ctx, tx, containerID)
	if err != nil {
		return err
	}
	// 必须绑定 logger
	if container.LoggerID == "" {
		return domain.NewDomainError("LOGGER_MISSING", "container must have bound logger before outbound", nil, domain.ErrConstraintViolation)
	}
	// 必须存在已确认的交接单
	handovers, err := s.repo.ListHandoversByContainerID(ctx, tx, containerID)
	if err != nil {
		return err
	}
	confirmed := false
	for _, h := range handovers {
		if h.Status == domain.StatusConfirmed {
			confirmed = true
			break
		}
	}
	if !confirmed {
		return domain.NewDomainError("HANDOVER_NOT_CONFIRMED", "handover must be confirmed before outbound", nil, domain.ErrUnconfirmedHandover)
	}
	if err := container.Transition(domain.StatusOutbound, now); err != nil {
		return err
	}
	container.OutboundAt = &now
	if err := s.repo.UpdateContainer(ctx, tx, container); err != nil {
		return err
	}
	logger, err := s.repo.GetLoggerByID(ctx, tx, container.LoggerID)
	if err != nil {
		return err
	}
	if err := logger.Transition(domain.StatusInTransit, now); err != nil {
		return err
	}
	if err := s.repo.UpdateLogger(ctx, tx, logger); err != nil {
		return err
	}
	// 盒和样本管保持 PLANNED，首条有效温度记录后才进入运输中。
	if err := s.writeAudit(ctx, tx, "container", containerID, "outbound", operator, now, nil); err != nil {
		return err
	}
	if err := s.writeStatusHistory(ctx, tx, "container", containerID, "outbound", domain.StatusBound, domain.StatusOutbound, operator, now, nil); err != nil {
		return err
	}
	if err := tx.Commit(); err != nil {
		return err
	}
	return nil
}

// RecordTemperature 途中温度采集。
func (s *TransferService) RecordTemperature(ctx context.Context, containerID, readingID string, value float64, operator string) error {
	now := time.Now().UTC()
	tx, err := s.repo.BeginTx(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	container, err := s.repo.GetContainerByID(ctx, tx, containerID)
	if err != nil {
		return err
	}
	if container.Status != domain.StatusOutbound && container.Status != domain.StatusInTransit {
		return domain.NewDomainError("CONTAINER_NOT_IN_TRANSIT", "container must be outbound or in transit to record temperature", map[string]interface{}{"status": container.Status}, domain.ErrConstraintViolation)
	}
	logger, err := s.repo.GetLoggerByID(ctx, tx, container.LoggerID)
	if err != nil {
		return err
	}
	// 检查温度并记录
	if violationErr := logger.RecordTemperature(value, now); violationErr != nil {
		fromStatus := container.Status
		if err := container.Transition(domain.StatusFailed, now); err != nil {
			return err
		}
		if err := s.repo.UpdateContainer(ctx, tx, container); err != nil {
			return err
		}
		reading := &domain.TemperatureReading{ID: readingID, ContainerID: containerID, LoggerID: logger.ID, Value: value, RecordedAt: now}
		if err := s.repo.CreateTemperatureReading(ctx, tx, reading); err != nil {
			return err
		}
		if err := s.writeAudit(ctx, tx, "container", containerID, "temperature_violation", operator, now, map[string]interface{}{"value": value}); err != nil {
			return err
		}
		if err := s.writeStatusHistory(ctx, tx, "container", containerID, "temperature_violation", fromStatus, domain.StatusFailed, operator, now, map[string]interface{}{"reading_id": readingID}); err != nil {
			return err
		}
		if err := tx.Commit(); err != nil {
			return err
		}
		return violationErr
	}
	// 正常记录
	reading := &domain.TemperatureReading{ID: readingID, ContainerID: containerID, LoggerID: logger.ID, Value: value, RecordedAt: now}
	if err := s.repo.CreateTemperatureReading(ctx, tx, reading); err != nil {
		return err
	}
	if err := s.repo.UpdateLogger(ctx, tx, logger); err != nil {
		return err
	}
	// 如果状态是 Outbound，推进到 InTransit
	if container.Status == domain.StatusOutbound {
		if err := container.Transition(domain.StatusInTransit, now); err != nil {
			return err
		}
		if err := s.repo.UpdateContainer(ctx, tx, container); err != nil {
			return err
		}
		if err := s.updateBoxesAndTubesForContainer(ctx, tx, containerID, domain.StatusInTransit, now); err != nil {
			return err
		}
	}
	if err := s.writeAudit(ctx, tx, "container", containerID, "record_temperature", operator, now, map[string]interface{}{"value": value}); err != nil {
		return err
	}
	if err := tx.Commit(); err != nil {
		return err
	}
	return nil
}

// ReturnContainer 回库复核。
func (s *TransferService) ReturnContainer(ctx context.Context, containerID, boxBarcode, operator string) error {
	now := time.Now().UTC()
	tx, err := s.repo.BeginTx(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	container, err := s.repo.GetContainerByID(ctx, tx, containerID)
	if err != nil {
		return err
	}
	// 规则：回库必须扫描盒级条码
	if err := s.rules.ValidateReturnBarcode(boxBarcode); err != nil {
		return err
	}
	// 检查条码对应的冻存盒是否属于本转运箱
	box, err := s.repo.GetBoxByBarcode(ctx, tx, boxBarcode)
	if err != nil {
		return err
	}
	associated, err := s.repo.ContainerHasBox(ctx, tx, containerID, box.ID)
	if err != nil {
		return err
	}
	if !associated {
		return domain.NewDomainError("BOX_CONTAINER_MISMATCH", "box does not belong to the requested container", map[string]interface{}{"box_id": box.ID, "container_id": containerID}, domain.ErrConstraintViolation)
	}
	if box.Status != domain.StatusInTransit && box.Status != domain.StatusReturnPending {
		return domain.NewDomainError("BOX_NOT_IN_TRANSIT", "box is not in transit or return pending", map[string]interface{}{"status": box.Status}, domain.ErrConstraintViolation)
	}
	// 检查温度记录仪全程无超限
	readings, err := s.repo.ListTemperatureReadingsByContainer(ctx, tx, containerID)
	if err != nil {
		return err
	}
	logger, err := s.repo.GetLoggerByID(ctx, tx, container.LoggerID)
	if err != nil {
		return err
	}
	if violationErr := s.rules.ValidateTemperatureWholeTrip(readings, logger.MinTemp, logger.MaxTemp); violationErr != nil {
		fromStatus := container.Status
		if err := container.Transition(domain.StatusFailed, now); err != nil {
			return err
		}
		if err := s.repo.UpdateContainer(ctx, tx, container); err != nil {
			return err
		}
		if err := s.writeAudit(ctx, tx, "container", containerID, "return_failed_temperature", operator, now, map[string]interface{}{"error": violationErr.Error()}); err != nil {
			return err
		}
		if err := s.writeStatusHistory(ctx, tx, "container", containerID, "return_failed_temperature", fromStatus, domain.StatusFailed, operator, now, nil); err != nil {
			return err
		}
		if err := tx.Commit(); err != nil {
			return err
		}
		return violationErr
	}
	// 推进状态到 ReturnPending / Returned / Completed
	if container.Status == domain.StatusInTransit {
		if err := container.Transition(domain.StatusReturnPending, now); err != nil {
			return err
		}
		if err := s.repo.UpdateContainer(ctx, tx, container); err != nil {
			return err
		}
	}
	if err := container.Transition(domain.StatusReturned, now); err != nil {
		return err
	}
	container.ReturnAt = &now
	if err := s.repo.UpdateContainer(ctx, tx, container); err != nil {
		return err
	}
	// 关联盒和样本管也必须依次经过待回库和已回库状态。
	if err := s.updateBoxesAndTubesForContainer(ctx, tx, containerID, domain.StatusReturnPending, now); err != nil {
		return err
	}
	if err := s.updateBoxesAndTubesForContainer(ctx, tx, containerID, domain.StatusReturned, now); err != nil {
		return err
	}
	if logger.Status == domain.StatusInTransit {
		if err := logger.Transition(domain.StatusReturnPending, now); err != nil {
			return err
		}
		if err := s.repo.UpdateLogger(ctx, tx, logger); err != nil {
			return err
		}
	}
	if err := logger.Transition(domain.StatusReturned, now); err != nil {
		return err
	}
	if err := s.repo.UpdateLogger(ctx, tx, logger); err != nil {
		return err
	}
	// 交接单完成
	handovers, err := s.repo.ListHandoversByContainerID(ctx, tx, containerID)
	if err != nil {
		return err
	}
	for _, h := range handovers {
		if h.Status == domain.StatusConfirmed {
			if err := h.Transition(domain.StatusCompleted, now); err != nil {
				return handoverCompletionError(h, err)
			}
			if err := s.repo.UpdateHandover(ctx, tx, h); err != nil {
				return err
			}
		}
	}
	if err := s.writeAudit(ctx, tx, "container", containerID, "return", operator, now, map[string]interface{}{"box_barcode": boxBarcode}); err != nil {
		return err
	}
	if err := s.writeStatusHistory(ctx, tx, "container", containerID, "return", domain.StatusInTransit, domain.StatusReturned, operator, now, nil); err != nil {
		return err
	}
	if err := tx.Commit(); err != nil {
		return err
	}
	return nil
}

// QueryTemperatureViolations 查询近30天温度超限统计。
func (s *TransferService) QueryTemperatureViolations(ctx context.Context, limit, offset int) ([]*domain.TemperatureViolationStat, error) {
	since := time.Now().UTC().AddDate(0, 0, -30)
	tx, err := s.repo.BeginTx(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	stats, err := s.repo.GetTemperatureViolationStats(ctx, tx, since, limit, offset)
	if err != nil {
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return stats, nil
}

// QueryOverdueContainers 筛选尚未回库且超过计划转运时长的转运箱。
func (s *TransferService) QueryOverdueContainers(ctx context.Context, limit, offset int) ([]*domain.OverdueContainer, error) {
	now := time.Now().UTC()
	type dbProvider interface {
		GetDB() *sql.DB
	}
	if dp, ok := s.repo.(dbProvider); ok {
		db := dp.GetDB()
		rows, err := db.QueryContext(ctx, `SELECT c.id, c.code, c.status, c.plan_end_at, COUNT(t.id) as tube_count
FROM containers c
LEFT JOIN container_boxes cb ON c.id = cb.container_id
LEFT JOIN boxes b ON cb.box_id = b.id
LEFT JOIN tubes t ON b.id = t.box_id
WHERE c.status NOT IN ('COMPLETED','CANCELLED','FAILED') AND c.plan_end_at IS NOT NULL AND c.plan_end_at < ?
GROUP BY c.id
ORDER BY c.plan_end_at ASC
LIMIT ? OFFSET ?`, now, limit, offset)
		if err != nil {
			return nil, err
		}
		defer rows.Close()
		var list []*domain.OverdueContainer
		for rows.Next() {
			var oc domain.OverdueContainer
			if err := rows.Scan(&oc.ContainerID, &oc.Code, &oc.Status, &oc.PlanEndAt, &oc.TubeCount); err != nil {
				return nil, err
			}
			oc.OverdueSince = *oc.PlanEndAt
			list = append(list, &oc)
		}
		return list, rows.Err()
	}
	return nil, fmt.Errorf("repository does not provide DB access")
}

// 辅助方法
func (s *TransferService) updateBoxesAndTubesForContainer(ctx context.Context, tx repository.Transaction, containerID string, newStatus domain.Status, now time.Time) error {
	// 查询关联的盒
	// 需要从 container_boxes 获取，但我们没有直接方法，可通过 SQL 查询。简便起见，假设我们通过一个方法获取所有关联盒。
	// 这里使用 repository 的 ListTubesByContainerID 获取 tubes，然后根据 tube 的 BoxID 更新盒状态。
	tubes, err := s.repo.ListTubesByContainerID(ctx, tx, containerID)
	if err != nil {
		return err
	}
	boxIDs := make(map[string]struct{})
	for _, t := range tubes {
		if _, ok := boxIDs[t.BoxID]; !ok {
			boxIDs[t.BoxID] = struct{}{}
			box, err := s.repo.GetBoxByID(ctx, tx, t.BoxID)
			if err != nil {
				return err
			}
			if err := box.Transition(newStatus, now); err != nil {
				return err
			}
			if err := s.repo.UpdateBox(ctx, tx, box); err != nil {
				return err
			}
		}
		if err := t.Transition(newStatus, now); err != nil {
			return err
		}
		if err := s.repo.UpdateTube(ctx, tx, t); err != nil {
			return err
		}
	}
	return nil
}

func (s *TransferService) writeAudit(ctx context.Context, tx repository.Transaction, objType, objID, action, operator string, now time.Time, ctxMap map[string]interface{}) error {
	log := &domain.AuditLog{ObjectType: objType, ObjectID: objID, Action: action, Operator: operator, Context: ctxMap, OccurredAt: now}
	if err := s.repo.CreateAuditLog(ctx, tx, log); err != nil {
		s.logger.Error("failed to write audit log", "error", err)
		return fmt.Errorf("write audit log: %w", err)
	}
	return nil
}

func (s *TransferService) writeStatusHistory(ctx context.Context, tx repository.Transaction, objType, objID, action string, from, to domain.Status, operator string, now time.Time, ctxMap map[string]interface{}) error {
	event := &domain.DomainEvent{EventID: newID(), ObjectType: objType, ObjectID: objID, Action: action, FromStatus: from, ToStatus: to, Operator: operator, Context: ctxMap, OccurredAt: now}
	if err := s.repo.CreateStatusHistory(ctx, tx, event); err != nil {
		s.logger.Error("failed to write status history", "error", err)
		return fmt.Errorf("write status history: %w", err)
	}
	return nil
}

func newID() string {
	return fmt.Sprintf("%d", time.Now().UnixNano())
}

// 输入结构
type BoxInput struct {
	ID       string `json:"id"`
	Barcode  string `json:"barcode"`
	Name     string `json:"name"`
	Location string `json:"location"`
	Operator string `json:"operator"`
}

type TubeInput struct {
	ID         string `json:"id"`
	BoxID      string `json:"box_id"`
	Barcode    string `json:"barcode"`
	SampleType string `json:"sample_type"`
	Operator   string `json:"operator"`
}

type LoggerInput struct {
	ID       string  `json:"id"`
	Serial   string  `json:"serial"`
	MinTemp  float64 `json:"min_temp"`
	MaxTemp  float64 `json:"max_temp"`
	Operator string  `json:"operator"`
}

type PlanInput struct {
	ContainerID   string    `json:"container_id"`
	ContainerCode string    `json:"container_code"`
	BoxIDs        []string  `json:"box_ids"`
	PlanStartAt   time.Time `json:"plan_start_at"`
	PlanEndAt     time.Time `json:"plan_end_at"`
	Operator      string    `json:"operator"`
}

type HandoverInput struct {
	ID          string `json:"id"`
	ContainerID string `json:"container_id"`
	Operator    string `json:"operator"`
	Notes       string `json:"notes"`
}

// 确保 json 包被使用（避免未使用）
var _ = json.Marshal

func handoverCompletionError(h *domain.Handover, cause error) error {
	return domain.NewDomainError(
		"HANDOVER_COMPLETION_FAILED",
		"handover cannot be completed after return",
		h.CompletionContext(),
		cause,
	)
}
