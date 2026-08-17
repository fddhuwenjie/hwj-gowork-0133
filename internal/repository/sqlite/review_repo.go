package sqlite

import (
	"context"
	"database/sql"
	"time"

	"cryotransfer/internal/domain/entity"
)

type ReviewTaskRepo struct {
	db *sql.DB
}

func (r *ReviewTaskRepo) Create(ctx context.Context, task *entity.ReviewTask) (int64, error) {
	res, err := r.db.ExecContext(ctx, `INSERT INTO review_tasks (task_no, related_entity_type, related_entity_id, review_type, status, assigned_to, created_at, completed_at) VALUES (?,?,?,?,?,?,?,?)`,
		task.TaskNo, task.RelatedEntityType, task.RelatedEntityID, task.ReviewType, task.Status, task.AssignedTo, task.CreatedAt, task.CompletedAt)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

func (r *ReviewTaskRepo) Complete(ctx context.Context, id int64, at time.Time) error {
	_, err := r.db.ExecContext(ctx, `UPDATE review_tasks SET status='COMPLETED', completed_at=? WHERE id=?`, at, id)
	return err
}
