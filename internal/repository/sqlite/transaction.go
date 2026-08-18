package sqlite

import (
	"context"
	"database/sql"
)

// Repository 实现 repository.Repository。
type Repository struct {
	db *sql.DB
}

// NewRepository 创建 SQLite 仓储。
func NewRepository(db *sql.DB) *Repository {
	return &Repository{db: db}
}

// BeginTx 开始事务。
func (r *Repository) BeginTx(ctx context.Context) (interface {
	Commit() error
	Rollback() error
}, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	return tx, nil
}

// sqlTx 包装 *sql.Tx，满足 repository.Transaction。
type sqlTx struct {
	*sql.Tx
}

func (tx *sqlTx) Commit() error { return tx.Tx.Commit() }
func (tx *sqlTx) Rollback() error { return tx.Tx.Rollback() }
