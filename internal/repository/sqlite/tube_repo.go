package sqlite

import (
	"context"
	"database/sql"
	"fmt"

	"cryotransfer/internal/domain"
)

func (r *Repository) createTube(ctx context.Context, tx *sql.Tx, tube *domain.Tube) error {
	_, err := tx.ExecContext(ctx, `INSERT INTO tubes (id, box_id, barcode, sample_type, status, version, created_at, updated_at) VALUES (?,?,?,?,?,?,?,?)`,
		tube.ID, tube.BoxID, tube.Barcode, tube.SampleType, tube.Status, tube.Version, tube.CreatedAt, tube.UpdatedAt)
	if err != nil {
		return fmt.Errorf("insert tube: %w", err)
	}
	return nil
}

func (r *Repository) CreateTube(ctx context.Context, tx interface {
	Commit() error
	Rollback() error
}, tube *domain.Tube) error {
	return r.createTube(ctx, tx.(*sql.Tx), tube)
}

func (r *Repository) GetTubeByID(ctx context.Context, tx interface {
	Commit() error
	Rollback() error
}, id string) (*domain.Tube, error) {
	var t domain.Tube
	err := tx.(*sql.Tx).QueryRowContext(ctx, `SELECT id, box_id, barcode, sample_type, status, version, created_at, updated_at FROM tubes WHERE id = ?`, id).
		Scan(&t.ID, &t.BoxID, &t.Barcode, &t.SampleType, &t.Status, &t.Version, &t.CreatedAt, &t.UpdatedAt)
	if err == sql.ErrNoRows {
		return nil, domain.ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("get tube: %w", err)
	}
	return &t, nil
}

func (r *Repository) UpdateTube(ctx context.Context, tx interface {
	Commit() error
	Rollback() error
}, tube *domain.Tube) error {
	res, err := tx.(*sql.Tx).ExecContext(ctx, `UPDATE tubes SET box_id=?, barcode=?, sample_type=?, status=?, version=?, updated_at=? WHERE id=? AND version=?`,
		tube.BoxID, tube.Barcode, tube.SampleType, tube.Status, tube.Version, tube.UpdatedAt, tube.ID, tube.Version-1)
	if err != nil {
		return fmt.Errorf("update tube: %w", err)
	}
	cnt, _ := res.RowsAffected()
	if cnt == 0 {
		return domain.ErrVersionConflict
	}
	return nil
}

func (r *Repository) ListTubesByBoxID(ctx context.Context, tx interface {
	Commit() error
	Rollback() error
}, boxID string) ([]*domain.Tube, error) {
	rows, err := tx.(*sql.Tx).QueryContext(ctx, `SELECT id, box_id, barcode, sample_type, status, version, created_at, updated_at FROM tubes WHERE box_id = ? ORDER BY barcode`, boxID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var list []*domain.Tube
	for rows.Next() {
		var t domain.Tube
		if err := rows.Scan(&t.ID, &t.BoxID, &t.Barcode, &t.SampleType, &t.Status, &t.Version, &t.CreatedAt, &t.UpdatedAt); err != nil {
			return nil, err
		}
		list = append(list, &t)
	}
	return list, rows.Err()
}

func (r *Repository) ListTubesByContainerID(ctx context.Context, tx interface {
	Commit() error
	Rollback() error
}, containerID string) ([]*domain.Tube, error) {
	// 通过转运箱关联的冻存盒间接获取样本管。实际需要一张容器-盒关联表，这里简化：查询该容器下所有盒的样本管。
	rows, err := tx.(*sql.Tx).QueryContext(ctx, `SELECT t.id, t.box_id, t.barcode, t.sample_type, t.status, t.version, t.created_at, t.updated_at FROM tubes t JOIN boxes b ON t.box_id = b.id JOIN container_boxes cb ON cb.box_id = b.id WHERE cb.container_id = ? ORDER BY t.barcode`, containerID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var list []*domain.Tube
	for rows.Next() {
		var t domain.Tube
		if err := rows.Scan(&t.ID, &t.BoxID, &t.Barcode, &t.SampleType, &t.Status, &t.Version, &t.CreatedAt, &t.UpdatedAt); err != nil {
			return nil, err
		}
		list = append(list, &t)
	}
	return list, rows.Err()
}

func (r *Repository) GetTubeByIDNoTx(ctx context.Context, id string) (*domain.Tube, error) {
	var t domain.Tube
	err := r.db.QueryRowContext(ctx, `SELECT id, box_id, barcode, sample_type, status, version, created_at, updated_at FROM tubes WHERE id = ?`, id).
		Scan(&t.ID, &t.BoxID, &t.Barcode, &t.SampleType, &t.Status, &t.Version, &t.CreatedAt, &t.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return &t, nil
}
