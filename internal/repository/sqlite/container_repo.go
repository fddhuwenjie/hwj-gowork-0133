package sqlite

import (
	"context"
	"database/sql"
	"fmt"
	"strings"

	"cryotransfer/internal/domain"
)

func (r *Repository) createContainer(ctx context.Context, tx *sql.Tx, c *domain.Container) error {
	_, err := tx.ExecContext(ctx, `INSERT INTO containers (id, code, status, version, logger_id, plan_start_at, plan_end_at, outbound_at, return_at, created_at, updated_at) VALUES (?,?,?,?,?,?,?,?,?,?,?)`,
		c.ID, c.Code, c.Status, c.Version, nullableString(c.LoggerID), c.PlanStartAt, c.PlanEndAt, c.OutboundAt, c.ReturnAt, c.CreatedAt, c.UpdatedAt)
	if err != nil {
		return fmt.Errorf("persist transfer container: %w", err)
	}
	return nil
}

func (r *Repository) CreateContainer(ctx context.Context, tx interface {
	Commit() error
	Rollback() error
}, c *domain.Container) error {
	return r.createContainer(ctx, tx.(*sql.Tx), c)
}

func (r *Repository) GetContainerByID(ctx context.Context, tx interface {
	Commit() error
	Rollback() error
}, id string) (*domain.Container, error) {
	var c domain.Container
	var loggerID sql.NullString
	err := tx.(*sql.Tx).QueryRowContext(ctx, `SELECT id, code, status, version, logger_id, plan_start_at, plan_end_at, outbound_at, return_at, created_at, updated_at FROM containers WHERE id = ?`, id).
		Scan(&c.ID, &c.Code, &c.Status, &c.Version, &loggerID, &c.PlanStartAt, &c.PlanEndAt, &c.OutboundAt, &c.ReturnAt, &c.CreatedAt, &c.UpdatedAt)
	if err == sql.ErrNoRows {
		return nil, domain.ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("get container: %w", err)
	}
	c.LoggerID = loggerID.String
	return &c, nil
}

func (r *Repository) UpdateContainer(ctx context.Context, tx interface {
	Commit() error
	Rollback() error
}, c *domain.Container) error {
	res, err := tx.(*sql.Tx).ExecContext(ctx, `UPDATE containers SET code=?, status=?, version=?, logger_id=?, plan_start_at=?, plan_end_at=?, outbound_at=?, return_at=?, updated_at=? WHERE id=? AND version=?`,
		c.Code, c.Status, c.Version, nullableString(c.LoggerID), c.PlanStartAt, c.PlanEndAt, c.OutboundAt, c.ReturnAt, c.UpdatedAt, c.ID, c.Version-1)
	if err != nil {
		return fmt.Errorf("update container: %w", err)
	}
	cnt, _ := res.RowsAffected()
	if cnt == 0 {
		return domain.ErrVersionConflict
	}
	return nil
}

func (r *Repository) ListContainers(ctx context.Context, tx interface {
	Commit() error
	Rollback() error
}, filter map[string]interface{}, limit, offset int) ([]*domain.Container, error) {
	q := `SELECT id, code, status, version, logger_id, plan_start_at, plan_end_at, outbound_at, return_at, created_at, updated_at FROM containers`
	var conds []string
	var args []interface{}
	if status, ok := filter["status"]; ok {
		conds = append(conds, "status = ?")
		args = append(args, status)
	}
	if code, ok := filter["code"]; ok {
		conds = append(conds, "code LIKE ?")
		args = append(args, "%"+code.(string)+"%")
	}
	if len(conds) > 0 {
		q += " WHERE " + strings.Join(conds, " AND ")
	}
	q += " ORDER BY created_at DESC LIMIT ? OFFSET ?"
	args = append(args, limit, offset)
	rows, err := tx.(*sql.Tx).QueryContext(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var list []*domain.Container
	for rows.Next() {
		var c domain.Container
		var loggerID sql.NullString
		if err := rows.Scan(&c.ID, &c.Code, &c.Status, &c.Version, &loggerID, &c.PlanStartAt, &c.PlanEndAt, &c.OutboundAt, &c.ReturnAt, &c.CreatedAt, &c.UpdatedAt); err != nil {
			return nil, err
		}
		c.LoggerID = loggerID.String
		list = append(list, &c)
	}
	return list, rows.Err()
}

// 容器-盒关联表支持（schema 中需有 container_boxes 表，我们在 schema 中补充）。
func (r *Repository) AddContainerBox(ctx context.Context, tx *sql.Tx, containerID, boxID string) error {
	_, err := tx.ExecContext(ctx, `INSERT INTO container_boxes (container_id, box_id) VALUES (?,?)`, containerID, boxID)
	if err != nil {
		return fmt.Errorf("add box to container: %w", err)
	}
	return nil
}

func (r *Repository) ContainerHasBox(ctx context.Context, tx interface {
	Commit() error
	Rollback() error
}, containerID, boxID string) (bool, error) {
	var exists int
	err := tx.(*sql.Tx).QueryRowContext(ctx, `SELECT EXISTS(
		SELECT 1 FROM container_boxes WHERE container_id = ? AND box_id = ?
	)`, containerID, boxID).Scan(&exists)
	if err != nil {
		return false, fmt.Errorf("check container box association: %w", err)
	}
	return exists == 1, nil
}

func containerInsertFields(c *domain.Container) []interface{} {
	return []interface{}{
		c.ID, c.Code, c.Status, c.Version,
		nullableString(c.LoggerID), c.PlanStartAt, c.PlanEndAt,
		c.OutboundAt, c.ReturnAt, c.CreatedAt, c.UpdatedAt,
	}
}
