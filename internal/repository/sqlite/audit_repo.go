package sqlite

import (
	"context"
	"database/sql"

	"cryotransfer/internal/domain/entity"
)

type AuditRepo struct {
	db *sql.DB
}

func (r *AuditRepo) Create(ctx context.Context, log *entity.AuditLog) error {
	_, err := r.db.ExecContext(ctx, `INSERT INTO audit_logs (actor, action, entity_type, entity_id, details, created_at) VALUES (?,?,?,?,?,?)`,
		log.Actor, log.Action, log.EntityType, log.EntityID, log.Details, log.CreatedAt)
	return err
}

func (r *AuditRepo) List(ctx context.Context, entityType string, page, pageSize int) ([]entity.AuditLog, int, error) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}
	offset := (page - 1) * pageSize
	query := `SELECT id, actor, action, entity_type, entity_id, details, created_at FROM audit_logs`
	args := []interface{}{}
	if entityType != "" {
		query += ` WHERE entity_type=?`
		args = append(args, entityType)
	}
	query += ` ORDER BY created_at DESC LIMIT ? OFFSET ?`
	args = append(args, pageSize, offset)
	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	var logs []entity.AuditLog
	for rows.Next() {
		var l entity.AuditLog
		if err := rows.Scan(&l.ID, &l.Actor, &l.Action, &l.EntityType, &l.EntityID, &l.Details, &l.CreatedAt); err != nil {
			return nil, 0, err
		}
		logs = append(logs, l)
	}
	var total int
	countQuery := `SELECT COUNT(*) FROM audit_logs`
	if entityType != "" {
		countQuery += ` WHERE entity_type=?`
		r.db.QueryRowContext(ctx, countQuery, entityType).Scan(&total)
	} else {
		r.db.QueryRowContext(ctx, countQuery).Scan(&total)
	}
	return logs, total, nil
}
