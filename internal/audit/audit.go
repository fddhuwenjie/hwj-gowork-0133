package audit

import (
	"context"
	"time"

	"cryotransfer/internal/domain"
	"cryotransfer/internal/repository"
)

// Service 审计服务，用于记录审计日志。
type Service struct {
	repo repository.Repository
}

func NewService(repo repository.Repository) *Service {
	return &Service{repo: repo}
}

// Log 记录一条审计日志，使用独立事务（如果调用方未提供事务）。
func (s *Service) Log(ctx context.Context, objType, objID, action, operator string, details map[string]interface{}) error {
	now := time.Now().UTC()
	log := &domain.AuditLog{
		ObjectType: objType,
		ObjectID:   objID,
		Action:     action,
		Operator:   operator,
		Context:    details,
		OccurredAt: now,
	}
	tx, err := s.repo.BeginTx(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if err := s.repo.CreateAuditLog(ctx, tx, log); err != nil {
		return err
	}
	return tx.Commit()
}

// List 查询审计日志。
func (s *Service) List(ctx context.Context, filter map[string]interface{}, limit, offset int) ([]*domain.AuditLog, error) {
	tx, err := s.repo.BeginTx(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	logs, err := s.repo.ListAuditLogs(ctx, tx, filter, limit, offset)
	if err != nil {
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return logs, nil
}
