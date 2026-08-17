package sqlite

import (
	"context"
	"database/sql"
	"time"

	"cryotransfer/internal/domain/entity"
)

type BackgroundTaskRepo struct {
	db *sql.DB
}

func (r *BackgroundTaskRepo) Create(ctx context.Context, task *entity.BackgroundTask) (int64, error) {
	res, err := r.db.ExecContext(ctx, `INSERT INTO background_tasks (task_type, payload, status, max_attempts, attempts, next_attempt_at, last_error, created_at, updated_at) VALUES (?,?,?,?,?,?,?,?,?)`,
		task.TaskType, task.Payload, task.Status, task.MaxAttempts, task.Attempts, task.NextAttemptAt, task.LastError, task.CreatedAt, task.UpdatedAt)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

func (r *BackgroundTaskRepo) ListPending(ctx context.Context, limit int) ([]entity.BackgroundTask, error) {
	rows, err := r.db.QueryContext(ctx, `SELECT id, task_type, payload, status, max_attempts, attempts, next_attempt_at, last_error, created_at, updated_at FROM background_tasks WHERE status IN ('PENDING','RUNNING') AND attempts < max_attempts ORDER BY next_attempt_at LIMIT ?`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var tasks []entity.BackgroundTask
	for rows.Next() {
		var t entity.BackgroundTask
		if err := rows.Scan(&t.ID, &t.TaskType, &t.Payload, &t.Status, &t.MaxAttempts, &t.Attempts, &t.NextAttemptAt, &t.LastError, &t.CreatedAt, &t.UpdatedAt); err != nil {
			return nil, err
		}
		tasks = append(tasks, t)
	}
	return tasks, nil
}

func (r *BackgroundTaskRepo) MarkRunning(ctx context.Context, id int64) error {
	_, err := r.db.ExecContext(ctx, `UPDATE background_tasks SET status='RUNNING', updated_at=? WHERE id=?`, time.Now(), id)
	return err
}

func (r *BackgroundTaskRepo) RecordAttempt(ctx context.Context, id int64, errMsg string, next time.Time) error {
	_, err := r.db.ExecContext(ctx, `UPDATE background_tasks SET attempts=attempts+1, last_error=?, next_attempt_at=?, status='PENDING', updated_at=? WHERE id=?`, errMsg, next, time.Now(), id)
	return err
}

func (r *BackgroundTaskRepo) MarkSuccess(ctx context.Context, id int64) error {
	_, err := r.db.ExecContext(ctx, `UPDATE background_tasks SET status='SUCCESS', updated_at=? WHERE id=?`, time.Now(), id)
	return err
}

func (r *BackgroundTaskRepo) MarkFailed(ctx context.Context, id int64, reason string) error {
	_, err := r.db.ExecContext(ctx, `UPDATE background_tasks SET status='FAILED', last_error=?, updated_at=? WHERE id=?`, reason, time.Now(), id)
	return err
}
