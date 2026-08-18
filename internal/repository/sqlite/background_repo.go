package sqlite

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"cryotransfer/internal/domain"
)

func (r *Repository) createBackgroundTask(ctx context.Context, tx *sql.Tx, task *domain.BackgroundTask) error {
	_, err := tx.ExecContext(ctx, `INSERT INTO background_tasks (task_type, status, retry_count, max_retries, next_run_at, last_error, terminal_error, created_at, updated_at) VALUES (?,?,?,?,?,?,?,?,?)`,
		task.TaskType, task.Status, task.RetryCount, task.MaxRetries, task.NextRunAt, task.LastError, task.TerminalError, task.CreatedAt, task.UpdatedAt)
	if err != nil {
		return fmt.Errorf("insert background task: %w", err)
	}
	return nil
}

func (r *Repository) CreateBackgroundTask(ctx context.Context, tx interface {
	Commit() error
	Rollback() error
}, task *domain.BackgroundTask) error {
	return r.createBackgroundTask(ctx, tx.(*sql.Tx), task)
}

func (r *Repository) GetBackgroundTaskByID(ctx context.Context, tx interface {
	Commit() error
	Rollback() error
}, id int64) (*domain.BackgroundTask, error) {
	var t domain.BackgroundTask
	err := tx.(*sql.Tx).QueryRowContext(ctx, `SELECT id, task_type, status, retry_count, max_retries, next_run_at, last_error, terminal_error, created_at, updated_at FROM background_tasks WHERE id = ?`, id).
		Scan(&t.ID, &t.TaskType, &t.Status, &t.RetryCount, &t.MaxRetries, &t.NextRunAt, &t.LastError, &t.TerminalError, &t.CreatedAt, &t.UpdatedAt)
	if err == sql.ErrNoRows {
		return nil, domain.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &t, nil
}

func (r *Repository) UpdateBackgroundTask(ctx context.Context, tx interface {
	Commit() error
	Rollback() error
}, task *domain.BackgroundTask) error {
	res, err := tx.(*sql.Tx).ExecContext(ctx, `UPDATE background_tasks SET status=?, retry_count=?, next_run_at=?, last_error=?, terminal_error=?, updated_at=? WHERE id=?`,
		task.Status, task.RetryCount, task.NextRunAt, task.LastError, task.TerminalError, task.UpdatedAt, task.ID)
	if err != nil {
		return fmt.Errorf("update background task: %w", err)
	}
	cnt, _ := res.RowsAffected()
	if cnt == 0 {
		return domain.ErrNotFound
	}
	return nil
}

func (r *Repository) ListPendingBackgroundTasks(ctx context.Context, tx interface {
	Commit() error
	Rollback() error
}, now time.Time, limit int) ([]*domain.BackgroundTask, error) {
	rows, err := tx.(*sql.Tx).QueryContext(ctx, `SELECT id, task_type, status, retry_count, max_retries, next_run_at, last_error, terminal_error, created_at, updated_at FROM background_tasks WHERE status = 'pending' AND next_run_at <= ? ORDER BY next_run_at ASC LIMIT ?`, now, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var tasks []*domain.BackgroundTask
	for rows.Next() {
		var t domain.BackgroundTask
		if err := rows.Scan(&t.ID, &t.TaskType, &t.Status, &t.RetryCount, &t.MaxRetries, &t.NextRunAt, &t.LastError, &t.TerminalError, &t.CreatedAt, &t.UpdatedAt); err != nil {
			return nil, err
		}
		tasks = append(tasks, &t)
	}
	return tasks, rows.Err()
}
