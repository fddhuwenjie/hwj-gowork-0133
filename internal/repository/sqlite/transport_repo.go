package sqlite

import (
	"context"
	"database/sql"
	"encoding/json"
	"time"

	"cryotransfer/internal/domain/entity"
)

type TransportBoxRepo struct {
	db *sql.DB
}

func (r *TransportBoxRepo) Create(ctx context.Context, tb *entity.TransportBox, boxIDsJSON string) (int64, error) {
	res, err := r.db.ExecContext(ctx, `INSERT INTO transport_boxes (barcode, status, route_plan, planned_duration_min, scheduled_start, actual_start, actual_end, current_node_index, box_ids, created_at, updated_at) VALUES (?,?,?,?,?,?,?,?,?,?,?)`,
		tb.Barcode, tb.Status, tb.RoutePlan, tb.PlannedDurationMin, tb.ScheduledStart, tb.ActualStart, tb.ActualEnd, tb.CurrentNodeIndex, boxIDsJSON, tb.CreatedAt, tb.UpdatedAt)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

func (r *TransportBoxRepo) GetByID(ctx context.Context, id int64) (*entity.TransportBox, error) {
	tb := &entity.TransportBox{}
	var boxIDsStr string
	err := r.db.QueryRowContext(ctx, `SELECT id, barcode, status, route_plan, planned_duration_min, scheduled_start, actual_start, actual_end, current_node_index, box_ids, created_at, updated_at FROM transport_boxes WHERE id=?`, id).
		Scan(&tb.ID, &tb.Barcode, &tb.Status, &tb.RoutePlan, &tb.PlannedDurationMin, &tb.ScheduledStart, &tb.ActualStart, &tb.ActualEnd, &tb.CurrentNodeIndex, &boxIDsStr, &tb.CreatedAt, &tb.UpdatedAt)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	json.Unmarshal([]byte(boxIDsStr), &tb.BoxIDs)
	return tb, nil
}

func (r *TransportBoxRepo) List(ctx context.Context, page, pageSize int) ([]entity.TransportBox, int, error) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}
	offset := (page - 1) * pageSize
	rows, err := r.db.QueryContext(ctx, `SELECT id, barcode, status, route_plan, planned_duration_min, scheduled_start, actual_start, actual_end, current_node_index, box_ids, created_at, updated_at FROM transport_boxes ORDER BY id LIMIT ? OFFSET ?`, pageSize, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	var boxes []entity.TransportBox
	for rows.Next() {
		var tb entity.TransportBox
		var boxIDsStr string
		if err := rows.Scan(&tb.ID, &tb.Barcode, &tb.Status, &tb.RoutePlan, &tb.PlannedDurationMin, &tb.ScheduledStart, &tb.ActualStart, &tb.ActualEnd, &tb.CurrentNodeIndex, &boxIDsStr, &tb.CreatedAt, &tb.UpdatedAt); err != nil {
			return nil, 0, err
		}
		json.Unmarshal([]byte(boxIDsStr), &tb.BoxIDs)
		boxes = append(boxes, tb)
	}
	var total int
	r.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM transport_boxes`).Scan(&total)
	return boxes, total, nil
}

func (r *TransportBoxRepo) UpdateStatus(ctx context.Context, id int64, status entity.TransportStatus) error {
	_, err := r.db.ExecContext(ctx, `UPDATE transport_boxes SET status=?, updated_at=? WHERE id=?`, status, time.Now(), id)
	return err
}

func (r *TransportBoxRepo) BindLogger(ctx context.Context, transportID, loggerID int64) error {
	// add a binding table if needed; simplified: update temperature_loggers table
	_, err := r.db.ExecContext(ctx, `UPDATE temperature_loggers SET status='BOUND' WHERE id=? AND status='AVAILABLE'`, loggerID)
	return err
}
