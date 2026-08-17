package service

import (
	"context"
	"errors"
	"fmt"
	"time"

	"cryotransfer/internal/domain/entity"
	"cryotransfer/internal/repository"
)

type BoxService struct {
	repos *repository.Repositories
}

func NewBoxService(repos *repository.Repositories) *BoxService {
	return &BoxService{repos: repos}
}

func (s *BoxService) CreateBox(ctx context.Context, barcode, name, position string, capacity int) (*entity.Box, error) {
	if barcode == "" || name == "" || position == "" {
		return nil, errors.New("barcode, name, position are required")
	}
	if capacity <= 0 {
		capacity = 100
	}
	box := &entity.Box{
		Barcode:  barcode,
		Name:     name,
		Position: position,
		Capacity: capacity,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}
	id, err := s.repos.Box.Create(ctx, box)
	if err != nil {
		return nil, err
	}
	box.ID = id
	return box, nil
}

func (s *BoxService) GetBoxByBarcode(ctx context.Context, barcode string) (*entity.Box, error) {
	return s.repos.Box.GetByBarcode(ctx, barcode)
}

func (s *BoxService) ListBoxes(ctx context.Context, page, pageSize int) ([]entity.Box, int, error) {
	return s.repos.Box.List(ctx, page, pageSize)
}

func (s *BoxService) UpdateBoxPosition(ctx context.Context, id int64, position string) error {
	return s.repos.Box.UpdatePosition(ctx, id, position)
}

func (s *BoxService) DeleteBox(ctx context.Context, id int64) error {
	// check tubes
	tubes, err := s.repos.Tube.ListByBox(ctx, id)
	if err != nil {
		return err
	}
	if len(tubes) > 0 {
		return fmt.Errorf("box %d still contains %d tubes", id, len(tubes))
	}
	return s.repos.Box.Delete(ctx, id)
}
