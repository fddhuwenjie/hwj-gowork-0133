package sqlite

import (
	"context"
	"database/sql"

	"cryotransfer/internal/domain/entity"
)

type TemperatureLoggerRepo struct {
	db *sql.DB
}

func (r *TemperatureLoggerRepo) Create(ctx context.Context, logger *entity.TemperatureLogger) (int64, error) {
	res, err := r.db.ExecContext(ctx, `INSERT INTO temperature_loggers (serial_number, calibration_cert_id, min_temp, max_temp, status, created_at) VALUES (?,?,?,?,?,?)`,
		logger.SerialNumber, logger.CalibrationCertID, logger.MinTemp, logger.MaxTemp, logger.Status, logger.CreatedAt)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

func (r *TemperatureLoggerRepo) GetByID(ctx context.Context, id int64) (*entity.TemperatureLogger, error) {
	l := &entity.TemperatureLogger{}
	err := r.db.QueryRowContext(ctx, `SELECT id, serial_number, calibration_cert_id, min_temp, max_temp, status, created_at FROM temperature_loggers WHERE id=?`, id).
		Scan(&l.ID, &l.SerialNumber, &l.CalibrationCertID, &l.MinTemp, &l.MaxTemp, &l.Status, &l.CreatedAt)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return l, nil
}

func (r *TemperatureLoggerRepo) GetBySerial(ctx context.Context, serial string) (*entity.TemperatureLogger, error) {
	l := &entity.TemperatureLogger{}
	err := r.db.QueryRowContext(ctx, `SELECT id, serial_number, calibration_cert_id, min_temp, max_temp, status, created_at FROM temperature_loggers WHERE serial_number=?`, serial).
		Scan(&l.ID, &l.SerialNumber, &l.CalibrationCertID, &l.MinTemp, &l.MaxTemp, &l.Status, &l.CreatedAt)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return l, nil
}

func (r *TemperatureLoggerRepo) List(ctx context.Context, page, pageSize int) ([]entity.TemperatureLogger, int, error) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}
	offset := (page - 1) * pageSize
	rows, err := r.db.QueryContext(ctx, `SELECT id, serial_number, calibration_cert_id, min_temp, max_temp, status, created_at FROM temperature_loggers ORDER BY id LIMIT ? OFFSET ?`, pageSize, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	var loggers []entity.TemperatureLogger
	for rows.Next() {
		var l entity.TemperatureLogger
		if err := rows.Scan(&l.ID, &l.SerialNumber, &l.CalibrationCertID, &l.MinTemp, &l.MaxTemp, &l.Status, &l.CreatedAt); err != nil {
			return nil, 0, err
		}
		loggers = append(loggers, l)
	}
	var total int
	r.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM temperature_loggers`).Scan(&total)
	return loggers, total, nil
}
