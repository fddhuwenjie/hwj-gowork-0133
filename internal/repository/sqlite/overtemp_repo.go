package sqlite

import (
	"context"
	"database/sql"

	"cryotransfer/internal/domain/entity"
)

type OvertempDisposalRepo struct {
	db *sql.DB
}

func (r *OvertempDisposalRepo) Create(ctx context.Context, d *entity.OvertempDisposal) (int64, error) {
	res, err := r.db.ExecContext(ctx, `INSERT INTO overtemp_disposals (disposal_no, transport_box_id, temperature_logger_id, occurred_at, temp, disposal_action, status, created_at) VALUES (?,?,?,?,?,?,?,?)`,
		d.DisposalNo, d.TransportBoxID, d.TemperatureLoggerID, d.OccurredAt, d.Temp, d.DisposalAction, d.Status, d.CreatedAt)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

func (r *OvertempDisposalRepo) ListByTransport(ctx context.Context, transportBoxID int64) ([]entity.OvertempDisposal, error) {
	rows, err := r.db.QueryContext(ctx, `SELECT id, disposal_no, transport_box_id, temperature_logger_id, occurred_at, temp, disposal_action, status, created_at FROM overtemp_disposals WHERE transport_box_id=? ORDER BY occurred_at DESC`, transportBoxID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var disposals []entity.OvertempDisposal
	for rows.Next() {
		var d entity.OvertempDisposal
		if err := rows.Scan(&d.ID, &d.DisposalNo, &d.TransportBoxID, &d.TemperatureLoggerID, &d.OccurredAt, &d.Temp, &d.DisposalAction, &d.Status, &d.CreatedAt); err != nil {
			return nil, err
		}
		disposals = append(disposals, d)
	}
	return disposals, nil
}
