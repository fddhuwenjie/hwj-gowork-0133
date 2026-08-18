package sqlite

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"cryotransfer/internal/domain"
)

func (r *Repository) createAuditLog(ctx context.Context, tx *sql.Tx, log *domain.AuditLog) error {
	ctxJSON, _ := json.Marshal(log.Context)
	_, err := tx.ExecContext(ctx, `INSERT INTO audit_logs (object_type, object_id, action, operator, context, occurred_at) VALUES (?,?,?,?,?,?)`,
		log.ObjectType, log.ObjectID, log.Action, log.Operator, string(ctxJSON), log.OccurredAt)
	if err != nil {
		return fmt.Errorf("insert audit log: %w", err)
	}
	return nil
}

func (r *Repository) CreateAuditLog(ctx context.Context, tx interface {
	Commit() error
	Rollback() error
}, log *domain.AuditLog) error {
	return r.createAuditLog(ctx, tx.(*sql.Tx), log)
}

func (r *Repository) ListAuditLogs(ctx context.Context, tx interface {
	Commit() error
	Rollback() error
}, filter map[string]interface{}, limit, offset int) ([]*domain.AuditLog, error) {
	q := `SELECT id, object_type, object_id, action, operator, context, occurred_at FROM audit_logs`
	var conds []string
	var args []interface{}
	if ot, ok := filter["object_type"]; ok {
		conds = append(conds, "object_type = ?")
		args = append(args, ot)
	}
	if oid, ok := filter["object_id"]; ok {
		conds = append(conds, "object_id = ?")
		args = append(args, oid)
	}
	if len(conds) > 0 {
		q += " WHERE " + strings.Join(conds, " AND ")
	}
	q += " ORDER BY occurred_at DESC LIMIT ? OFFSET ?"
	args = append(args, limit, offset)
	rows, err := tx.(*sql.Tx).QueryContext(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var logs []*domain.AuditLog
	for rows.Next() {
		var l domain.AuditLog
		var ctxStr string
		if err := rows.Scan(&l.ID, &l.ObjectType, &l.ObjectID, &l.Action, &l.Operator, &ctxStr, &l.OccurredAt); err != nil {
			return nil, err
		}
		if ctxStr != "" {
			_ = json.Unmarshal([]byte(ctxStr), &l.Context)
		}
		logs = append(logs, &l)
	}
	return logs, rows.Err()
}

var _ = time.Now
