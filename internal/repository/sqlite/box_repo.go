package sqlite

import (
	"context"
	"database/sql"
	"time"

	"cryotransfer/internal/domain/entity"
)

type BoxRepo struct {
	db *sql.DB
}

func (r *BoxRepo) Create(ctx context.Context, box *entity.Box) (int64, error) {
	res, err := r.db.ExecContext(ctx, `INSERT INTO boxes (barcode, name, position, capacity, created_at, updated_at) VALUES (?,?,?,?,?,?)`,
		box.Barcode, box.Name, box.Position, box.Capacity, box.CreatedAt, box.UpdatedAt)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

func (r *BoxRepo) GetByID(ctx context.Context, id int64) (*entity.Box, error) {
	box := &entity.Box{}
	err := r.db.QueryRowContext(ctx, `SELECT id, barcode, name, position, capacity, created_at, updated_at FROM boxes WHERE id=?`, id).
		Scan(&box.ID, &box.Barcode, &box.Name, &box.Position, &box.Capacity, &box.CreatedAt, &box.UpdatedAt)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return box, nil
}

func (r *BoxRepo) GetByBarcode(ctx context.Context, barcode string) (*entity.Box, error) {
	box := &entity.Box{}
	err := r.db.QueryRowContext(ctx, `SELECT id, barcode, name, position, capacity, created_at, updated_at FROM boxes WHERE barcode=?`, barcode).
		Scan(&box.ID, &box.Barcode, &box.Name, &box.Position, &box.Capacity, &box.CreatedAt, &box.UpdatedAt)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return box, nil
}

func (r *BoxRepo) List(ctx context.Context, page, pageSize int) ([]entity.Box, int, error) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}
	offset := (page - 1) * pageSize
	rows, err := r.db.QueryContext(ctx, `SELECT id, barcode, name, position, capacity, created_at, updated_at FROM boxes ORDER BY id LIMIT ? OFFSET ?`, pageSize, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	var boxes []entity.Box
	for rows.Next() {
		var b entity.Box
		if err := rows.Scan(&b.ID, &b.Barcode, &b.Name, &b.Position, &b.Capacity, &b.CreatedAt, &b.UpdatedAt); err != nil {
			return nil, 0, err
		}
		boxes = append(boxes, b)
	}
	var total int
	r.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM boxes`).Scan(&total)
	return boxes, total, nil
}

func (r *BoxRepo) UpdatePosition(ctx context.Context, id int64, position string) error {
	_, err := r.db.ExecContext(ctx, `UPDATE boxes SET position=?, updated_at=? WHERE id=?`, position, time.Now(), id)
	return err
}

func (r *BoxRepo) Delete(ctx context.Context, id int64) error {
	_, err := r.db.ExecContext(ctx, `DELETE FROM boxes WHERE id=?`, id)
	return err
}
