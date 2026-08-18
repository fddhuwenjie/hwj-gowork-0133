package sqlite

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"cryotransfer/internal/domain"
)

func (r *Repository) createTemperatureReading(ctx context.Context, tx *sql.Tx, rd *domain.TemperatureReading) error {
	_, err := tx.ExecContext(ctx, `INSERT INTO temperature_readings (id, container_id, logger_id, value, recorded_at) VALUES (?,?,?,?,?)`,
		rd.ID, rd.ContainerID, rd.LoggerID, rd.Value, rd.RecordedAt)
	if err != nil {
		return fmt.Errorf("insert temp reading: %w", err)
	}
	return nil
}

func (r *Repository) CreateTemperatureReading(ctx context.Context, tx interface {
	Commit() error
	Rollback() error
}, reading *domain.TemperatureReading) error {
	return r.createTemperatureReading(ctx, tx.(*sql.Tx), reading)
}

func (r *Repository) ListTemperatureReadingsByContainer(ctx context.Context, tx interface {
	Commit() error
	Rollback() error
}, containerID string) ([]*domain.TemperatureReading, error) {
	rows, err := tx.(*sql.Tx).QueryContext(ctx, `SELECT id, container_id, logger_id, value, recorded_at FROM temperature_readings WHERE container_id = ? ORDER BY recorded_at`, containerID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var list []*domain.TemperatureReading
	for rows.Next() {
		var rd domain.TemperatureReading
		if err := rows.Scan(&rd.ID, &rd.ContainerID, &rd.LoggerID, &rd.Value, &rd.RecordedAt); err != nil {
			return nil, err
		}
		list = append(list, &rd)
	}
	return list, rows.Err()
}

func (r *Repository) ListTemperatureViolationsSince(ctx context.Context, tx interface {
	Commit() error
	Rollback() error
}, since time.Time) ([]*domain.TemperatureReading, error) {
	rows, err := tx.(*sql.Tx).QueryContext(ctx, `SELECT tr.id, tr.container_id, tr.logger_id, tr.value, tr.recorded_at FROM temperature_readings tr JOIN loggers l ON tr.logger_id = l.id WHERE tr.recorded_at >= ? AND (tr.value < l.min_temp OR tr.value > l.max_temp) ORDER BY tr.recorded_at`, since)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var list []*domain.TemperatureReading
	for rows.Next() {
		var rd domain.TemperatureReading
		if err := rows.Scan(&rd.ID, &rd.ContainerID, &rd.LoggerID, &rd.Value, &rd.RecordedAt); err != nil {
			return nil, err
		}
		list = append(list, &rd)
	}
	return list, rows.Err()
}

func (r *Repository) GetTemperatureViolationStats(ctx context.Context, tx interface {
	Commit() error
	Rollback() error
}, since time.Time, limit, offset int) ([]*domain.TemperatureViolationStat, error) {
	q := `SELECT c.id, COUNT(DISTINCT tr.id) as violation_count, COUNT(DISTINCT t.id) as tube_count, MIN(tr.recorded_at) as first_violation, MAX(tr.recorded_at) as last_violation
FROM containers c
JOIN temperature_readings tr ON c.id = tr.container_id
JOIN loggers l ON tr.logger_id = l.id
LEFT JOIN container_boxes cb ON c.id = cb.container_id
LEFT JOIN boxes b ON cb.box_id = b.id
LEFT JOIN tubes t ON b.id = t.box_id
WHERE tr.recorded_at >= ? AND (tr.value < l.min_temp OR tr.value > l.max_temp)
GROUP BY c.id
ORDER BY violation_count DESC, c.id
LIMIT ? OFFSET ?`
	rows, err := tx.(*sql.Tx).QueryContext(ctx, q, since, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var stats []*domain.TemperatureViolationStat
	for rows.Next() {
		var s domain.TemperatureViolationStat
		if err := rows.Scan(&s.ContainerID, &s.ViolationCount, &s.TubeCount, &s.FirstViolation, &s.LastViolation); err != nil {
			return nil, err
		}
		stats = append(stats, &s)
	}
	return stats, rows.Err()
}
