package service

import (
	"context"
	"errors"
	"time"

	"cryotransfer/internal/domain/entity"
	"cryotransfer/internal/domain/rules"
	"cryotransfer/internal/repository"
)

type TubeService struct {
	repos *repository.Repositories
}

func NewTubeService(repos *repository.Repositories) *TubeService {
	return &TubeService{repos: repos}
}

func (s *TubeService) CreateTube(ctx context.Context, barcode string, boxID int64, sampleName string, volumeMl float64) (*entity.Tube, error) {
	if barcode == "" || boxID <= 0 || sampleName == "" || volumeMl <= 0 {
		return nil, errors.New("invalid tube data")
	}
	// ensure box exists
	box, err := s.repos.Box.GetByID(ctx, boxID)
	if err != nil {
		return nil, err
	}
	if err := rules.EnsureTubeBoxExists(entity.Tube{}, true); err != nil && box == nil {
		return nil, err
	}
	tube := &entity.Tube{
		Barcode:    barcode,
		BoxID:      boxID,
		SampleName: sampleName,
		VolumeMl:   volumeMl,
		Status:     entity.TubeInStorage,
		CreatedAt:  time.Now(),
		UpdatedAt:  time.Now(),
	}
	id, err := s.repos.Tube.Create(ctx, tube)
	if err != nil {
		return nil, err
	}
	tube.ID = id
	return tube, nil
}

func (s *TubeService) GetTubeByBarcode(ctx context.Context, barcode string) (*entity.Tube, error) {
	return s.repos.Tube.GetByBarcode(ctx, barcode)
}

func (s *TubeService) ListTubesByBox(ctx context.Context, boxID int64) ([]entity.Tube, error) {
	return s.repos.Tube.ListByBox(ctx, boxID)
}

func (s *TubeService) UpdateTubeStatus(ctx context.Context, id int64, status entity.TubeStatus) error {
	return s.repos.Tube.UpdateStatus(ctx, id, status)
}
