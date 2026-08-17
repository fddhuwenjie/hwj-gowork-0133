package service

import (
	"context"
	"time"

	"cryotransfer/internal/domain/entity"
	"cryotransfer/internal/repository"
)

type AuditService struct {
	repos *repository.Repositories
}

func NewAuditService(repos *repository.Repositories) *AuditService {
	return &AuditService{repos: repos}
}

func (s *AuditService) Log(ctx context.Context, actor, action, entityType string, entityID *int64, details string) error {
	log := &entity.AuditLog{
		Actor:      actor,
		Action:     action,
		EntityType: entityType,
		EntityID:   entityID,
		Details:    details,
		CreatedAt:  time.Now(),
	}
	return s.repos.Audit.Create(ctx, log)
}

func (s *AuditService) List(ctx context.Context, entityType string, page, pageSize int) ([]entity.AuditLog, int, error) {
	return s.repos.Audit.List(ctx, entityType, page, pageSize)
}
