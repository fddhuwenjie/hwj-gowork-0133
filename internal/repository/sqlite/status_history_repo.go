package sqlite

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"

	"cryotransfer/internal/domain"
)

func (r *Repository) createStatusHistory(ctx context.Context, tx *sql.Tx, event *domain.DomainEvent) error {
	ctxJSON, _ := json.Marshal(event.Context)
	_, err := tx.ExecContext(ctx, `INSERT INTO status_history (event_id, object_type, object_id, action, from_status, to_status, operator, context, occurred_at) VALUES (?,?,?,?,?,?,?,?,?)`,
		event.EventID, event.ObjectType, event.ObjectID, event.Action, event.FromStatus, event.ToStatus, event.Operator, string(ctxJSON), event.OccurredAt)
	if err != nil {
		return fmt.Errorf("insert status history: %w", err)
	}
	return nil
}

func (r *Repository) CreateStatusHistory(ctx context.Context, tx interface {
	Commit() error
	Rollback() error
}, event *domain.DomainEvent) error {
	return r.createStatusHistory(ctx, tx.(*sql.Tx), event)
}

func (r *Repository) ListStatusHistoryByObject(ctx context.Context, tx interface {
	Commit() error
	Rollback() error
}, objectType, objectID string) ([]*domain.DomainEvent, error) {
	rows, err := tx.(*sql.Tx).QueryContext(ctx, `SELECT event_id, object_type, object_id, action, from_status, to_status, operator, context, occurred_at FROM status_history WHERE object_type = ? AND object_id = ? ORDER BY occurred_at`, objectType, objectID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var events []*domain.DomainEvent
	for rows.Next() {
		var e domain.DomainEvent
		var ctxStr string
		if err := rows.Scan(&e.EventID, &e.ObjectType, &e.ObjectID, &e.Action, &e.FromStatus, &e.ToStatus, &e.Operator, &ctxStr, &e.OccurredAt); err != nil {
			return nil, err
		}
		if ctxStr != "" {
			_ = json.Unmarshal([]byte(ctxStr), &e.Context)
		}
		events = append(events, &e)
	}
	return events, rows.Err()
}
