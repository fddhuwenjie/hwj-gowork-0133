package sqlite

import (
	"context"
	"database/sql"
	"time"

	"cryotransfer/internal/domain/entity"
)

type HandoverRepo struct {
	db *sql.DB
}

func (r *HandoverRepo) Create(ctx context.Context, hs *entity.HandoverSheet) (int64, error) {
	res, err := r.db.ExecContext(ctx, `INSERT INTO handover_sheets (sheet_no, transport_box_id, from_party, to_party, status, handed_at, received_at, from_signature, to_signature, created_at) VALUES (?,?,?,?,?,?,?,?,?,?)`,
		hs.SheetNo, hs.TransportBoxID, hs.FromParty, hs.ToParty, hs.Status, hs.HandedAt, hs.ReceivedAt, hs.FromSignature, hs.ToSignature, hs.CreatedAt)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

func (r *HandoverRepo) GetByID(ctx context.Context, id int64) (*entity.HandoverSheet, error) {
	hs := &entity.HandoverSheet{}
	err := r.db.QueryRowContext(ctx, `SELECT id, sheet_no, transport_box_id, from_party, to_party, status, handed_at, received_at, from_signature, to_signature, created_at FROM handover_sheets WHERE id=?`, id).
		Scan(&hs.ID, &hs.SheetNo, &hs.TransportBoxID, &hs.FromParty, &hs.ToParty, &hs.Status, &hs.HandedAt, &hs.ReceivedAt, &hs.FromSignature, &hs.ToSignature, &hs.CreatedAt)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return hs, nil
}

func (r *HandoverRepo) Confirm(ctx context.Context, id int64, fromSig, toSig string, at time.Time) error {
	_, err := r.db.ExecContext(ctx, `UPDATE handover_sheets SET status='CONFIRMED', from_signature=?, to_signature=?, handed_at=?, received_at=? WHERE id=?`, fromSig, toSig, at, at, id)
	return err
}
