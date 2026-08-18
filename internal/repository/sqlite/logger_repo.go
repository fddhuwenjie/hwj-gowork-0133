package sqlite

import (
	"context"
	"database/sql"
	"fmt"

	"cryotransfer/internal/domain"
)

func (r *Repository) createLogger(ctx context.Context, tx *sql.Tx, l *domain.Logger) error {
	_, err := tx.ExecContext(ctx, `INSERT INTO loggers (id, serial, status, version, min_temp, max_temp, created_at, updated_at) VALUES (?,?,?,?,?,?,?,?)`,
		l.ID, l.Serial, l.Status, l.Version, l.MinTemp, l.MaxTemp, l.CreatedAt, l.UpdatedAt)
	if err != nil {
		return fmt.Errorf("insert logger: %w", err)
	}
	return nil
}

func (r *Repository) CreateLogger(ctx context.Context, tx interface {
	Commit() error
	Rollback() error
}, logger *domain.Logger) error {
	return r.createLogger(ctx, tx.(*sql.Tx), logger)
}

func (r *Repository) GetLoggerByID(ctx context.Context, tx interface {
	Commit() error
	Rollback() error
}, id string) (*domain.Logger, error) {
	var l domain.Logger
	err := tx.(*sql.Tx).QueryRowContext(ctx, `SELECT id, serial, status, version, min_temp, max_temp, created_at, updated_at FROM loggers WHERE id = ?`, id).
		Scan(&l.ID, &l.Serial, &l.Status, &l.Version, &l.MinTemp, &l.MaxTemp, &l.CreatedAt, &l.UpdatedAt)
	if err == sql.ErrNoRows {
		return nil, domain.ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("get logger: %w", err)
	}
	return &l, nil
}

func (r *Repository) UpdateLogger(ctx context.Context, tx interface {
	Commit() error
	Rollback() error
}, logger *domain.Logger) error {
	res, err := tx.(*sql.Tx).ExecContext(ctx, `UPDATE loggers SET serial=?, status=?, version=?, min_temp=?, max_temp=?, updated_at=? WHERE id=? AND version=?`,
		logger.Serial, logger.Status, logger.Version, logger.MinTemp, logger.MaxTemp, logger.UpdatedAt, logger.ID, logger.Version-1)
	if err != nil {
		return fmt.Errorf("update logger: %w", err)
	}
	cnt, _ := res.RowsAffected()
	if cnt == 0 {
		return domain.ErrVersionConflict
	}
	return nil
}

func (r *Repository) ListLoggers(ctx context.Context, tx interface {
	Commit() error
	Rollback() error
}, status domain.Status, limit, offset int) ([]*domain.Logger, error) {
	rows, err := tx.(*sql.Tx).QueryContext(ctx, `SELECT id, serial, status, version, min_temp, max_temp, created_at, updated_at FROM loggers WHERE status = ? ORDER BY created_at DESC LIMIT ? OFFSET ?`, status, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var list []*domain.Logger
	for rows.Next() {
		var l domain.Logger
		if err := rows.Scan(&l.ID, &l.Serial, &l.Status, &l.Version, &l.MinTemp, &l.MaxTemp, &l.CreatedAt, &l.UpdatedAt); err != nil {
			return nil, err
		}
		list = append(list, &l)
	}
	return list, rows.Err()
}
