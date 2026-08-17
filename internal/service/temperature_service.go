package service

import (
	"context"
	"errors"
	"fmt"
	"time"

	"cryotransfer/internal/domain/entity"
	"cryotransfer/internal/repository"
)

type TemperatureService struct {
	repos *repository.Repositories
}

func NewTemperatureService(repos *repository.Repositories) *TemperatureService {
	return &TemperatureService{repos: repos}
}

func (s *TemperatureService) RecordTemperature(ctx context.Context, transportBoxID, loggerID int64, temp float64, at time.Time) error {
	logger, err := s.repos.TemperatureLogger.GetByID(ctx, loggerID)
	if err != nil {
		return err
	}
	if logger == nil {
		return errors.New("temperature logger not found")
	}
	if temp < logger.MinTemp || temp > logger.MaxTemp {
		_, err := s.repos.OvertempDisposal.Create(ctx, &entity.OvertempDisposal{
			DisposalNo:          fmt.Sprintf("OT-%d-%d", transportBoxID, time.Now().Unix()),
			TransportBoxID:      transportBoxID,
			TemperatureLoggerID: loggerID,
			OccurredAt:          at,
			Temp:                temp,
			DisposalAction:      "AUTO_HOLD",
			Status:              entity.DisposalOpen,
			CreatedAt:           time.Now(),
		})
		if err != nil {
			return err
		}
		return errors.New("temperature outside logger thresholds, overtemp disposal created")
	}
	return nil
}

func (s *TemperatureService) ListOvertempDisposals(ctx context.Context, transportBoxID int64) ([]entity.OvertempDisposal, error) {
	return s.repos.OvertempDisposal.ListByTransport(ctx, transportBoxID)
}
