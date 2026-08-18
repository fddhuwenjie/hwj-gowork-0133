package sqlite

import (
	"database/sql"
	"fmt"
)

const schemaSQL = `
PRAGMA foreign_keys = ON;

CREATE TABLE IF NOT EXISTS boxes (
    id TEXT PRIMARY KEY,
    barcode TEXT NOT NULL UNIQUE,
    name TEXT NOT NULL,
    status TEXT NOT NULL,
    version INTEGER NOT NULL,
    location TEXT NOT NULL,
    created_at TIMESTAMP NOT NULL,
    updated_at TIMESTAMP NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_boxes_status ON boxes(status);
CREATE INDEX IF NOT EXISTS idx_boxes_barcode ON boxes(barcode);

CREATE TABLE IF NOT EXISTS tubes (
    id TEXT PRIMARY KEY,
    box_id TEXT NOT NULL,
    barcode TEXT NOT NULL UNIQUE,
    sample_type TEXT NOT NULL,
    status TEXT NOT NULL,
    version INTEGER NOT NULL,
    created_at TIMESTAMP NOT NULL,
    updated_at TIMESTAMP NOT NULL,
    FOREIGN KEY (box_id) REFERENCES boxes(id)
);
CREATE INDEX IF NOT EXISTS idx_tubes_box_id ON tubes(box_id);
CREATE INDEX IF NOT EXISTS idx_tubes_status ON tubes(status);
CREATE INDEX IF NOT EXISTS idx_tubes_barcode ON tubes(barcode);

CREATE TABLE IF NOT EXISTS containers (
    id TEXT PRIMARY KEY,
    code TEXT NOT NULL UNIQUE,
    status TEXT NOT NULL,
    version INTEGER NOT NULL,
    logger_id TEXT,
    plan_start_at TIMESTAMP,
    plan_end_at TIMESTAMP,
    outbound_at TIMESTAMP,
    return_at TIMESTAMP,
    created_at TIMESTAMP NOT NULL,
    updated_at TIMESTAMP NOT NULL,
    FOREIGN KEY (logger_id) REFERENCES loggers(id)
);
CREATE INDEX IF NOT EXISTS idx_containers_status ON containers(status);
CREATE INDEX IF NOT EXISTS idx_containers_code ON containers(code);
CREATE INDEX IF NOT EXISTS idx_containers_plan_end ON containers(plan_end_at);

CREATE TABLE IF NOT EXISTS container_boxes (
    container_id TEXT NOT NULL,
    box_id TEXT NOT NULL,
    PRIMARY KEY (container_id, box_id),
    FOREIGN KEY (container_id) REFERENCES containers(id) ON DELETE CASCADE,
    FOREIGN KEY (box_id) REFERENCES boxes(id) ON DELETE RESTRICT
);
CREATE INDEX IF NOT EXISTS idx_container_boxes_box_id ON container_boxes(box_id);

CREATE TABLE IF NOT EXISTS loggers (
    id TEXT PRIMARY KEY,
    serial TEXT NOT NULL UNIQUE,
    status TEXT NOT NULL,
    version INTEGER NOT NULL,
    min_temp REAL NOT NULL,
    max_temp REAL NOT NULL,
    created_at TIMESTAMP NOT NULL,
    updated_at TIMESTAMP NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_loggers_status ON loggers(status);

CREATE TABLE IF NOT EXISTS handovers (
    id TEXT PRIMARY KEY,
    container_id TEXT NOT NULL,
    status TEXT NOT NULL,
    version INTEGER NOT NULL,
    operator TEXT NOT NULL,
    reviewer TEXT,
    notes TEXT,
    created_at TIMESTAMP NOT NULL,
    updated_at TIMESTAMP NOT NULL,
    FOREIGN KEY (container_id) REFERENCES containers(id)
);
CREATE INDEX IF NOT EXISTS idx_handovers_container_id ON handovers(container_id);

CREATE TABLE IF NOT EXISTS temperature_readings (
    id TEXT PRIMARY KEY,
    container_id TEXT NOT NULL,
    logger_id TEXT NOT NULL,
    value REAL NOT NULL,
    recorded_at TIMESTAMP NOT NULL,
    FOREIGN KEY (container_id) REFERENCES containers(id),
    FOREIGN KEY (logger_id) REFERENCES loggers(id)
);
CREATE INDEX IF NOT EXISTS idx_temp_readings_container_time ON temperature_readings(container_id, recorded_at);
CREATE INDEX IF NOT EXISTS idx_temp_readings_recorded_at ON temperature_readings(recorded_at);

CREATE TABLE IF NOT EXISTS idempotency_records (
    key TEXT PRIMARY KEY,
    object_type TEXT NOT NULL,
    object_id TEXT NOT NULL,
    action TEXT NOT NULL,
    result TEXT,
    created_at TIMESTAMP NOT NULL
);

CREATE TABLE IF NOT EXISTS audit_logs (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    object_type TEXT NOT NULL,
    object_id TEXT NOT NULL,
    action TEXT NOT NULL,
    operator TEXT,
    context TEXT,
    occurred_at TIMESTAMP NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_audit_logs_object ON audit_logs(object_type, object_id);
CREATE INDEX IF NOT EXISTS idx_audit_logs_occurred_at ON audit_logs(occurred_at);

CREATE TABLE IF NOT EXISTS status_history (
    event_id TEXT PRIMARY KEY,
    object_type TEXT NOT NULL,
    object_id TEXT NOT NULL,
    action TEXT NOT NULL,
    from_status TEXT,
    to_status TEXT,
    operator TEXT,
    context TEXT,
    occurred_at TIMESTAMP NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_status_history_object ON status_history(object_type, object_id);

CREATE TABLE IF NOT EXISTS background_tasks (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    task_type TEXT NOT NULL,
    status TEXT NOT NULL,
    retry_count INTEGER NOT NULL DEFAULT 0,
    max_retries INTEGER NOT NULL DEFAULT 5,
    next_run_at TIMESTAMP NOT NULL,
    last_error TEXT,
    terminal_error TEXT,
    created_at TIMESTAMP NOT NULL,
    updated_at TIMESTAMP NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_background_tasks_status_next_run ON background_tasks(status, next_run_at);
`

// Migrate 执行数据库 schema 初始化，可重复执行。
func Migrate(db *sql.DB) error {
	_, err := db.Exec(schemaSQL)
	if err != nil {
		return fmt.Errorf("migrate schema: %w", err)
	}
	return nil
}
