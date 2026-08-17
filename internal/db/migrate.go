package db

import (
	"database/sql"
)

func Migrate(db *sql.DB) error {
	stmts := []string{
		`CREATE TABLE IF NOT EXISTS boxes (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			barcode TEXT NOT NULL UNIQUE,
			name TEXT NOT NULL,
			position TEXT NOT NULL,
			capacity INTEGER NOT NULL DEFAULT 100,
			created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
			updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
		)`,
		`CREATE TABLE IF NOT EXISTS tubes (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			barcode TEXT NOT NULL UNIQUE,
			box_id INTEGER NOT NULL,
			sample_name TEXT NOT NULL,
			volume_ml REAL NOT NULL,
			status TEXT NOT NULL DEFAULT 'IN_STORAGE',
			created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
			updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
			FOREIGN KEY (box_id) REFERENCES boxes(id)
		)`,
		`CREATE TABLE IF NOT EXISTS transport_boxes (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			barcode TEXT NOT NULL UNIQUE,
			status TEXT NOT NULL DEFAULT 'PLANNED',
			route_plan TEXT NOT NULL,
			planned_duration_min INTEGER NOT NULL,
			scheduled_start DATETIME,
			actual_start DATETIME,
			actual_end DATETIME,
			current_node_index INTEGER NOT NULL DEFAULT 0,
			box_ids TEXT NOT NULL DEFAULT '[]',
			created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
			updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
		)`,
		`CREATE TABLE IF NOT EXISTS temperature_loggers (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			serial_number TEXT NOT NULL UNIQUE,
			calibration_cert_id INTEGER,
			min_temp REAL NOT NULL DEFAULT -80,
			max_temp REAL NOT NULL DEFAULT -60,
			status TEXT NOT NULL DEFAULT 'AVAILABLE',
			created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
			FOREIGN KEY (calibration_cert_id) REFERENCES calibration_certs(id)
		)`,
		`CREATE TABLE IF NOT EXISTS handover_sheets (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			sheet_no TEXT NOT NULL UNIQUE,
			transport_box_id INTEGER NOT NULL,
			from_party TEXT NOT NULL,
			to_party TEXT NOT NULL,
			status TEXT NOT NULL DEFAULT 'DRAFT',
			handed_at DATETIME,
			received_at DATETIME,
			from_signature TEXT,
			to_signature TEXT,
			created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
			FOREIGN KEY (transport_box_id) REFERENCES transport_boxes(id)
		)`,
		`CREATE TABLE IF NOT EXISTS insulation_batches (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			batch_no TEXT NOT NULL UNIQUE,
			material_type TEXT NOT NULL,
			expiry_date DATE NOT NULL,
			created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
		)`,
		`CREATE TABLE IF NOT EXISTS container_precools (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			task_no TEXT NOT NULL UNIQUE,
			transport_box_id INTEGER NOT NULL,
			status TEXT NOT NULL DEFAULT 'PENDING',
			started_at DATETIME,
			completed_at DATETIME,
			operator TEXT,
			FOREIGN KEY (transport_box_id) REFERENCES transport_boxes(id)
		)`,
		`CREATE TABLE IF NOT EXISTS route_nodes (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			transport_box_id INTEGER NOT NULL,
			sequence INTEGER NOT NULL,
			location TEXT NOT NULL,
			arrival_deadline DATETIME,
			status TEXT NOT NULL DEFAULT 'PENDING',
			FOREIGN KEY (transport_box_id) REFERENCES transport_boxes(id)
		)`,
		`CREATE TABLE IF NOT EXISTS calibration_certs (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			cert_no TEXT NOT NULL UNIQUE,
			device_serial TEXT NOT NULL,
			calibrated_at DATE NOT NULL,
			expires_at DATE NOT NULL,
			created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
		)`,
		`CREATE TABLE IF NOT EXISTS overtemp_disposals (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			disposal_no TEXT NOT NULL UNIQUE,
			transport_box_id INTEGER NOT NULL,
			temperature_logger_id INTEGER NOT NULL,
			occurred_at DATETIME NOT NULL,
			temp REAL NOT NULL,
			disposal_action TEXT NOT NULL,
			status TEXT NOT NULL DEFAULT 'OPEN',
			created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
			FOREIGN KEY (transport_box_id) REFERENCES transport_boxes(id),
			FOREIGN KEY (temperature_logger_id) REFERENCES temperature_loggers(id)
		)`,
		`CREATE TABLE IF NOT EXISTS return_resets (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			reset_no TEXT NOT NULL UNIQUE,
			transport_box_id INTEGER NOT NULL,
			box_barcode TEXT NOT NULL,
			status TEXT NOT NULL DEFAULT 'PENDING',
			reset_at DATETIME,
			operator TEXT,
			created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
			FOREIGN KEY (transport_box_id) REFERENCES transport_boxes(id)
		)`,
		`CREATE TABLE IF NOT EXISTS rule_versions (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			rule_code TEXT NOT NULL,
			version INTEGER NOT NULL,
			description TEXT NOT NULL,
			effective_from DATETIME NOT NULL,
			effective_to DATETIME,
			active INTEGER NOT NULL DEFAULT 1,
			UNIQUE(rule_code, version)
		)`,
		`CREATE TABLE IF NOT EXISTS execution_batches (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			batch_no TEXT NOT NULL UNIQUE,
			operation_type TEXT NOT NULL,
			total_count INTEGER NOT NULL,
			success_count INTEGER NOT NULL DEFAULT 0,
			failed_count INTEGER NOT NULL DEFAULT 0,
			status TEXT NOT NULL DEFAULT 'RUNNING',
			created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
			updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
		)`,
		`CREATE TABLE IF NOT EXISTS exception_events (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			event_type TEXT NOT NULL,
			entity_type TEXT NOT NULL,
			entity_id INTEGER NOT NULL,
			message TEXT NOT NULL,
			occurred_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
			resolved INTEGER NOT NULL DEFAULT 0
		)`,
		`CREATE TABLE IF NOT EXISTS review_tasks (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			task_no TEXT NOT NULL UNIQUE,
			related_entity_type TEXT NOT NULL,
			related_entity_id INTEGER NOT NULL,
			review_type TEXT NOT NULL,
			status TEXT NOT NULL DEFAULT 'PENDING',
			assigned_to TEXT,
			created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
			completed_at DATETIME
		)`,
		`CREATE TABLE IF NOT EXISTS audit_logs (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			actor TEXT NOT NULL,
			action TEXT NOT NULL,
			entity_type TEXT NOT NULL,
			entity_id INTEGER,
			details TEXT,
			created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
		)`,
		`CREATE TABLE IF NOT EXISTS background_tasks (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			task_type TEXT NOT NULL,
			payload TEXT NOT NULL,
			status TEXT NOT NULL DEFAULT 'PENDING',
			max_attempts INTEGER NOT NULL DEFAULT 3,
			attempts INTEGER NOT NULL DEFAULT 0,
			next_attempt_at DATETIME,
			last_error TEXT,
			created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
			updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
		)`,
		`CREATE INDEX IF NOT EXISTS idx_tubes_box_id ON tubes(box_id)`,
		`CREATE INDEX IF NOT EXISTS idx_transport_boxes_status ON transport_boxes(status)`,
		`CREATE INDEX IF NOT EXISTS idx_handover_sheets_transport ON handover_sheets(transport_box_id)`,
		`CREATE INDEX IF NOT EXISTS idx_route_nodes_transport ON route_nodes(transport_box_id)`,
		`CREATE INDEX IF NOT EXISTS idx_overtemp_transport ON overtemp_disposals(transport_box_id)`,
		`CREATE INDEX IF NOT EXISTS idx_audit_entity ON audit_logs(entity_type, entity_id)`,
	}
	for _, stmt := range stmts {
		if _, err := db.Exec(stmt); err != nil {
			return err
		}
	}
	return nil
}
