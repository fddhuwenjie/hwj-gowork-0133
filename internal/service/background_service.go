package service

import (
	"context"
	"encoding/json"
	"log"
	"time"

	"cryotransfer/internal/domain/entity"
	"cryotransfer/internal/repository"
)

type BackgroundRunner struct {
	repos   *repository.Repositories
	services *Services
	stopCh  chan struct{}
}

func NewBackgroundRunner(services *Services) *BackgroundRunner {
	return &BackgroundRunner{
		repos:   services.Repos,
		services: services,
		stopCh:  make(chan struct{}),
	}
}

func (r *BackgroundRunner) Start(ctx context.Context) {
	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-ticker.C:
			r.processPendingTasks(ctx)
		case <-r.stopCh:
			return
		}
	}
}

func (r *BackgroundRunner) Stop() {
	close(r.stopCh)
}

func (r *BackgroundRunner) processPendingTasks(ctx context.Context) {
	tasks, err := r.repos.BackgroundTask.ListPending(ctx, 10)
	if err != nil {
		log.Printf("background task fetch error: %v", err)
		return
	}
	for _, task := range tasks {
		if task.Attempts >= task.MaxAttempts {
			r.repos.BackgroundTask.MarkFailed(ctx, task.ID, "max attempts reached")
			continue
		}
		r.repos.BackgroundTask.MarkRunning(ctx, task.ID)
		err := r.executeTask(ctx, task)
		if err != nil {
			task.Attempts++
			next := time.Now().Add(time.Duration(task.Attempts*5) * time.Minute)
			r.repos.BackgroundTask.RecordAttempt(ctx, task.ID, err.Error(), next)
		} else {
			r.repos.BackgroundTask.MarkSuccess(ctx, task.ID)
		}
	}
}

func (r *BackgroundRunner) executeTask(ctx context.Context, task entity.BackgroundTask) error {
	// implement based on task type
	switch task.TaskType {
	case "AUTO_RETURN_RESET":
		var payload struct {
			TransportBoxID int64 `json:"transport_box_id"`
		}
		if err := json.Unmarshal([]byte(task.Payload), &payload); err != nil {
			return err
		}
		// call return reset service
		// simplified
		return nil
	default:
		return nil
	}
}
