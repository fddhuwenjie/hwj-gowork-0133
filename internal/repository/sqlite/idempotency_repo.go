package sqlite

import (
	"context"
	"database/sql"
	"fmt"

	"cryotransfer/internal/domain"
)

func (r *Repository) createIdempotencyRecord(ctx context.Context, tx *sql.Tx, record *domain.IdempotencyRecord) error {
	_, err := tx.ExecContext(ctx, `INSERT INTO idempotency_records (key, object_type, object_id, action, result, created_at) VALUES (?,?,?,?,?,?)`,
		record.Key, record.ObjectType, record.ObjectID, record.Action, record.Result, record.CreatedAt)
	if err != nil {
		return fmt.Errorf("insert idempotency: %w", err)
	}
	return nil
}

func (r *Repository) CreateIdempotencyRecord(ctx context.Context, tx interface {
	Commit() error
	Rollback() error
}, record *domain.IdempotencyRecord) error {
	return r.createIdempotencyRecord(ctx, tx.(*sql.Tx), record)
}

func (r *Repository) GetIdempotencyRecord(ctx context.Context, tx interface {
	Commit() error
	Rollback() error
}, key string) (*domain.IdempotencyRecord, error) {
	var rec domain.IdempotencyRecord
	err := tx.(*sql.Tx).QueryRowContext(ctx, `SELECT key, object_type, object_id, action, result, created_at FROM idempotency_records WHERE key = ?`, key).
		Scan(&rec.Key, &rec.ObjectType, &rec.ObjectID, &rec.Action, &rec.Result, &rec.CreatedAt)
	if err == sql.ErrNoRows {
		return nil, domain.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &rec, nil
}
