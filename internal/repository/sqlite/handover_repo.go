package sqlite

import (
	"context"
	"database/sql"
	"fmt"

	"cryotransfer/internal/domain"
)

func (r *Repository) createHandover(ctx context.Context, tx *sql.Tx, h *domain.Handover) error {
	_, err := tx.ExecContext(ctx, `INSERT INTO handovers (id, container_id, status, version, operator, reviewer, notes, created_at, updated_at) VALUES (?,?,?,?,?,?,?,?,?)`,
		h.ID, h.ContainerID, h.Status, h.Version, h.Operator, h.Reviewer, h.Notes, h.CreatedAt, h.UpdatedAt)
	if err != nil {
		return fmt.Errorf("insert handover: %w", err)
	}
	return nil
}

func (r *Repository) CreateHandover(ctx context.Context, tx interface {
	Commit() error
	Rollback() error
}, handover *domain.Handover) error {
	return r.createHandover(ctx, tx.(*sql.Tx), handover)
}

func (r *Repository) GetHandoverByID(ctx context.Context, tx interface {
	Commit() error
	Rollback() error
}, id string) (*domain.Handover, error) {
	var h domain.Handover
	err := tx.(*sql.Tx).QueryRowContext(ctx, `SELECT id, container_id, status, version, operator, reviewer, notes, created_at, updated_at FROM handovers WHERE id = ?`, id).
		Scan(&h.ID, &h.ContainerID, &h.Status, &h.Version, &h.Operator, &h.Reviewer, &h.Notes, &h.CreatedAt, &h.UpdatedAt)
	if err == sql.ErrNoRows {
		return nil, domain.ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("get handover: %w", err)
	}
	return &h, nil
}

func (r *Repository) UpdateHandover(ctx context.Context, tx interface {
	Commit() error
	Rollback() error
}, handover *domain.Handover) error {
	res, err := tx.(*sql.Tx).ExecContext(ctx, `UPDATE handovers SET container_id=?, status=?, version=?, operator=?, reviewer=?, notes=?, updated_at=? WHERE id=? AND version=?`,
		handover.ContainerID, handover.Status, handover.Version, handover.Operator, handover.Reviewer, handover.Notes, handover.UpdatedAt, handover.ID, handover.Version-1)
	if err != nil {
		return fmt.Errorf("update handover: %w", err)
	}
	cnt, _ := res.RowsAffected()
	if cnt == 0 {
		return domain.ErrVersionConflict
	}
	return nil
}

func (r *Repository) ListHandoversByContainerID(ctx context.Context, tx interface {
	Commit() error
	Rollback() error
}, containerID string) ([]*domain.Handover, error) {
	rows, err := tx.(*sql.Tx).QueryContext(ctx, `SELECT id, container_id, status, version, operator, reviewer, notes, created_at, updated_at FROM handovers WHERE container_id = ? ORDER BY created_at`, containerID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var list []*domain.Handover
	for rows.Next() {
		var h domain.Handover
		if err := rows.Scan(&h.ID, &h.ContainerID, &h.Status, &h.Version, &h.Operator, &h.Reviewer, &h.Notes, &h.CreatedAt, &h.UpdatedAt); err != nil {
			return nil, err
		}
		list = append(list, &h)
	}
	return list, rows.Err()
}
