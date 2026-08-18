package sqlite

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"time"

	"cryotransfer/internal/domain"
)

func (r *Repository) CreateBox(ctx context.Context, tx interface {
	Commit() error
	Rollback() error
}, box *domain.Box) error {
	return r.createBox(ctx, tx, box)
}

func (r *Repository) createBox(ctx context.Context, tx interface {
	Commit() error
	Rollback() error
}, box *domain.Box) error {
	_, err := tx.(*sql.Tx).ExecContext(ctx, `INSERT INTO boxes (id, barcode, name, status, version, location, created_at, updated_at) VALUES (?,?,?,?,?,?,?,?)`,
		box.ID, box.Barcode, box.Name, box.Status, box.Version, box.Location, box.CreatedAt, box.UpdatedAt)
	if err != nil {
		return fmt.Errorf("insert box: %w", err)
	}
	return nil
}

func (r *Repository) GetBoxByID(ctx context.Context, tx interface {
	Commit() error
	Rollback() error
}, id string) (*domain.Box, error) {
	var b domain.Box
	err := tx.(*sql.Tx).QueryRowContext(ctx, `SELECT id, barcode, name, status, version, location, created_at, updated_at FROM boxes WHERE id = ?`, id).
		Scan(&b.ID, &b.Barcode, &b.Name, &b.Status, &b.Version, &b.Location, &b.CreatedAt, &b.UpdatedAt)
	if err == sql.ErrNoRows {
		return nil, domain.ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("get box: %w", err)
	}
	return &b, nil
}

func (r *Repository) GetBoxByBarcode(ctx context.Context, tx interface {
	Commit() error
	Rollback() error
}, barcode string) (*domain.Box, error) {
	var b domain.Box
	err := tx.(*sql.Tx).QueryRowContext(ctx, `SELECT id, barcode, name, status, version, location, created_at, updated_at FROM boxes WHERE barcode = ?`, barcode).
		Scan(&b.ID, &b.Barcode, &b.Name, &b.Status, &b.Version, &b.Location, &b.CreatedAt, &b.UpdatedAt)
	if err == sql.ErrNoRows {
		return nil, domain.ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("get box by barcode: %w", err)
	}
	return &b, nil
}

func (r *Repository) UpdateBox(ctx context.Context, tx interface {
	Commit() error
	Rollback() error
}, box *domain.Box) error {
	// 乐观锁：WHERE 同时校验读取时的版本号（新版本 = 旧版本 + 1）。
	// 若受影响行数为 0，说明读取后已被其它请求修改（或行已删除），返回版本冲突，
	// 从而保留先写入的数据，并明确告知后提交的请求发生冲突。
	res, err := tx.(*sql.Tx).ExecContext(ctx, `UPDATE boxes SET barcode=?, name=?, status=?, version=?, location=?, updated_at=? WHERE id=? AND version=?`,
		box.Barcode, box.Name, box.Status, box.Version, box.Location, box.UpdatedAt, box.ID, box.Version-1)
	if err != nil {
		return fmt.Errorf("update box: %w", err)
	}
	cnt, _ := res.RowsAffected()
	if cnt == 0 {
		return domain.ErrVersionConflict
	}
	return nil
}

func (r *Repository) ListBoxes(ctx context.Context, tx interface {
	Commit() error
	Rollback() error
}, filter map[string]interface{}, limit, offset int) ([]*domain.Box, error) {
	q := `SELECT id, barcode, name, status, version, location, created_at, updated_at FROM boxes`
	var conds []string
	var args []interface{}
	if status, ok := filter["status"]; ok {
		conds = append(conds, "status = ?")
		args = append(args, status)
	}
	if name, ok := filter["name"]; ok {
		conds = append(conds, "name LIKE ?")
		args = append(args, "%"+name.(string)+"%")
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
	var list []*domain.Box
	for rows.Next() {
		var b domain.Box
		if err := rows.Scan(&b.ID, &b.Barcode, &b.Name, &b.Status, &b.Version, &b.Location, &b.CreatedAt, &b.UpdatedAt); err != nil {
			return nil, err
		}
		list = append(list, &b)
	}
	return list, rows.Err()
}

func (r *Repository) GetBoxByIDNoTx(ctx context.Context, id string) (*domain.Box, error) {
	var b domain.Box
	err := r.db.QueryRowContext(ctx, `SELECT id, barcode, name, status, version, location, created_at, updated_at FROM boxes WHERE id = ?`, id).
		Scan(&b.ID, &b.Barcode, &b.Name, &b.Status, &b.Version, &b.Location, &b.CreatedAt, &b.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return &b, nil
}

var _ = time.Now

func boxUpdateFields(box *domain.Box) []interface{} {
	return []interface{}{
		box.Barcode,
		box.Name,
		box.Status,
		box.Version,
		box.Location,
		box.UpdatedAt,
		box.ID,
		box.Version - 1,
	}
}
