package sqlite

import (
	"context"
	"database/sql"
	"time"

	"cryotransfer/internal/domain/entity"
)

type TubeRepo struct {
	db *sql.DB
}

func (r *TubeRepo) Create(ctx context.Context, tube *entity.Tube) (int64, error) {
	res, err := r.db.ExecContext(ctx, `INSERT INTO tubes (barcode, box_id, sample_name, volume_ml, status, created_at, updated_at) VALUES (?,?,?,?,?,?,?)`,
		tube.Barcode, tube.BoxID, tube.SampleName, tube.VolumeMl, tube.Status, tube.CreatedAt, tube.UpdatedAt)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

func (r *TubeRepo) GetByID(ctx context.Context, id int64) (*entity.Tube, error) {
	t := &entity.Tube{}
	err := r.db.QueryRowContext(ctx, `SELECT id, barcode, box_id, sample_name, volume_ml, status, created_at, updated_at FROM tubes WHERE id=?`, id).
		Scan(&t.ID, &t.Barcode, &t.BoxID, &t.SampleName, &t.VolumeMl, &t.Status, &t.CreatedAt, &t.UpdatedAt)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return t, nil
}

func (r *TubeRepo) GetByBarcode(ctx context.Context, barcode string) (*entity.Tube, error) {
	t := &entity.Tube{}
	err := r.db.QueryRowContext(ctx, `SELECT id, barcode, box_id, sample_name, volume_ml, status, created_at, updated_at FROM tubes WHERE barcode=?`, barcode).
		Scan(&t.ID, &t.Barcode, &t.BoxID, &t.SampleName, &t.VolumeMl, &t.Status, &t.CreatedAt, &t.UpdatedAt)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return t, nil
}

func (r *TubeRepo) ListByBox(ctx context.Context, boxID int64) ([]entity.Tube, error) {
	rows, err := r.db.QueryContext(ctx, `SELECT id, barcode, box_id, sample_name, volume_ml, status, created_at, updated_at FROM tubes WHERE box_id=? ORDER BY id`, boxID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var tubes []entity.Tube
	for rows.Next() {
		var t entity.Tube
		if err := rows.Scan(&t.ID, &t.Barcode, &t.BoxID, &t.SampleName, &t.VolumeMl, &t.Status, &t.CreatedAt, &t.UpdatedAt); err != nil {
			return nil, err
		}
		tubes = append(tubes, t)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return tubes, nil
}

func (r *TubeRepo) UpdateStatus(ctx context.Context, id int64, status entity.TubeStatus) error {
	_, err := r.db.ExecContext(ctx, `UPDATE tubes SET status=?, updated_at=? WHERE id=?`, status, time.Now(), id)
	return err
}
