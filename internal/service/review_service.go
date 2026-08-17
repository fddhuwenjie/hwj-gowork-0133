package service

import (
	"context"
	"time"

	"cryotransfer/internal/domain/entity"
	"cryotransfer/internal/repository"
)

type ReviewService struct {
	repos *repository.Repositories
}

func NewReviewService(repos *repository.Repositories) *ReviewService {
	return &ReviewService{repos: repos}
}

func (s *ReviewService) CreateReviewTask(ctx context.Context, taskNo string, entityType string, entityID int64, reviewType, assignedTo string) (*entity.ReviewTask, error) {
	task := &entity.ReviewTask{
		TaskNo:            taskNo,
		RelatedEntityType: entityType,
		RelatedEntityID:   entityID,
		ReviewType:        reviewType,
		AssignedTo:        assignedTo,
		Status:            entity.ReviewPending,
		CreatedAt:         time.Now(),
	}
	id, err := s.repos.ReviewTask.Create(ctx, task)
	if err != nil {
		return nil, err
	}
	task.ID = id
	return task, nil
}

func (s *ReviewService) CompleteReview(ctx context.Context, taskID int64) error {
	now := time.Now()
	return s.repos.ReviewTask.Complete(ctx, taskID, now)
}
