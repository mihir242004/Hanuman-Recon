package database

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"time"

	_ "github.com/mattn/go-sqlite3"
)

// Database represents the SQLite database connection
type Database struct {
	db *sql.DB
}

// NewDatabase creates a new database connection and initializes the schema
func NewDatabase(dbPath string) (*Database, error) {
	// Create database directory if it doesn't exist
	if err := os.MkdirAll(filepath.Dir(dbPath), 0755); err != nil {
		return nil, fmt.Errorf("could not create database directory: %w", err)
	}

	// Open database connection
	db, err := sql.Open("sqlite3", dbPath)
	if err != nil {
		return nil, fmt.Errorf("could not open database: %w", err)
	}

	// Test connection
	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("could not connect to database: %w", err)
	}

	database := &Database{db: db}

	// Initialize schema
	if err := database.initSchema(); err != nil {
		return nil, fmt.Errorf("could not initialize database schema: %w", err)
	}

	return database, nil
}

// Close closes the database connection
func (d *Database) Close() error {
	return d.db.Close()
}

// GetDB returns the underlying database connection
func (d *Database) GetDB() *sql.DB {
	return d.db
}

// initSchema creates the database tables if they don't exist
func (d *Database) initSchema() error {
	schema := `
	-- Scans table
	CREATE TABLE IF NOT EXISTS scans (
		id TEXT PRIMARY KEY,
		target TEXT NOT NULL,
		type TEXT NOT NULL CHECK (type IN ('network', 'web', 'domain')),
		status TEXT NOT NULL DEFAULT 'queued' CHECK (status IN ('queued', 'running', 'completed', 'failed', 'cancelled')),
		progress INTEGER DEFAULT 0 CHECK (progress >= 0 AND progress <= 100),
		options TEXT, -- JSON configuration
		started_at TIMESTAMP,
		completed_at TIMESTAMP,
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
		error_message TEXT
	);

	-- Scan results table
	CREATE TABLE IF NOT EXISTS scan_results (
		id TEXT PRIMARY KEY,
		scan_id TEXT NOT NULL,
		result_type TEXT NOT NULL, -- 'host', 'port', 'subdomain', 'dns_record', 'service', 'banner', etc.
		data TEXT NOT NULL, -- JSON result data
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
		FOREIGN KEY (scan_id) REFERENCES scans(id) ON DELETE CASCADE
	);

	-- Configuration table
	CREATE TABLE IF NOT EXISTS configuration (
		key TEXT PRIMARY KEY,
		value TEXT NOT NULL,
		updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
	);

	-- Tags table for organizing scans
	CREATE TABLE IF NOT EXISTS tags (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		name TEXT UNIQUE NOT NULL,
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
	);

	-- Scan tags junction table
	CREATE TABLE IF NOT EXISTS scan_tags (
		scan_id TEXT NOT NULL,
		tag_id INTEGER NOT NULL,
		PRIMARY KEY (scan_id, tag_id),
		FOREIGN KEY (scan_id) REFERENCES scans(id) ON DELETE CASCADE,
		FOREIGN KEY (tag_id) REFERENCES tags(id) ON DELETE CASCADE
	);

	-- Saved searches table
	CREATE TABLE IF NOT EXISTS saved_searches (
		id TEXT PRIMARY KEY,
		name TEXT NOT NULL,
		query TEXT NOT NULL, -- JSON representation of search criteria
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
	);

	-- Create indexes for better performance
	CREATE INDEX IF NOT EXISTS idx_scans_target ON scans(target);
	CREATE INDEX IF NOT EXISTS idx_scans_type ON scans(type);
	CREATE INDEX IF NOT EXISTS idx_scans_status ON scans(status);
	CREATE INDEX IF NOT EXISTS idx_scans_created_at ON scans(created_at);
	CREATE INDEX IF NOT EXISTS idx_scan_results_scan_id ON scan_results(scan_id);
	CREATE INDEX IF NOT EXISTS idx_scan_results_result_type ON scan_results(result_type);
	CREATE INDEX IF NOT EXISTS idx_scan_results_created_at ON scan_results(created_at);
	CREATE INDEX IF NOT EXISTS idx_tags_name ON tags(name);
	`

	if _, err := d.db.Exec(schema); err != nil {
		return fmt.Errorf("could not create database schema: %w", err)
	}

	return nil
}

// CreateScan creates a new scan record
func (d *Database) CreateScan(scan *Scan) error {
	query := `
		INSERT INTO scans (id, target, type, status, options, created_at)
		VALUES (?, ?, ?, ?, ?, ?)
	`

	_, err := d.db.Exec(query, scan.ID, scan.Target, scan.Type, scan.Status, scan.Options, time.Now())
	if err != nil {
		return fmt.Errorf("could not create scan: %w", err)
	}

	return nil
}

// UpdateScan updates an existing scan record
func (d *Database) UpdateScan(scan *Scan) error {
	query := `
		UPDATE scans
		SET status = ?, progress = ?, started_at = ?, completed_at = ?, error_message = ?
		WHERE id = ?
	`

	_, err := d.db.Exec(query, scan.Status, scan.Progress, scan.StartedAt, scan.CompletedAt, scan.ErrorMessage, scan.ID)
	if err != nil {
		return fmt.Errorf("could not update scan: %w", err)
	}

	return nil
}

// GetScan retrieves a scan by ID
func (d *Database) GetScan(id string) (*Scan, error) {
	query := `
		SELECT id, target, type, status, progress, options, started_at, completed_at, created_at, error_message
		FROM scans
		WHERE id = ?
	`

	scan := &Scan{}
	var startedAt, completedAt sql.NullTime

	err := d.db.QueryRow(query, id).Scan(
		&scan.ID, &scan.Target, &scan.Type, &scan.Status,
		&scan.Progress, &scan.Options, &startedAt, &completedAt,
		&scan.CreatedAt, &scan.ErrorMessage,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("scan not found")
		}
		return nil, fmt.Errorf("could not get scan: %w", err)
	}

	if startedAt.Valid {
		scan.StartedAt = &startedAt.Time
	}
	if completedAt.Valid {
		scan.CompletedAt = &completedAt.Time
	}

	return scan, nil
}

// ListScans retrieves a list of scans with pagination and filtering
func (d *Database) ListScans(limit, offset int, scanType, status string) ([]*Scan, int, error) {
	// Build the base query
	query := `
		SELECT id, target, type, status, progress, options, started_at, completed_at, created_at, error_message
		FROM scans
		WHERE 1=1
	`
	var args []interface{}
	argIndex := 1

	// Add filters
	if scanType != "" {
		query += fmt.Sprintf(" AND type = $%d", argIndex)
		args = append(args, scanType)
		argIndex++
	}

	if status != "" {
		query += fmt.Sprintf(" AND status = $%d", argIndex)
		args = append(args, status)
		argIndex++
	}

	// Add ordering
	query += " ORDER BY created_at DESC"

	// Get total count
	countQuery := "SELECT COUNT(*) FROM scans WHERE 1=1"
	countArgs := []interface{}{}
	argIndex = 1

	if scanType != "" {
		countQuery += fmt.Sprintf(" AND type = $%d", argIndex)
		countArgs = append(countArgs, scanType)
		argIndex++
	}

	if status != "" {
		countQuery += fmt.Sprintf(" AND status = $%d", argIndex)
		countArgs = append(countArgs, status)
	}

	var total int
	err := d.db.QueryRow(countQuery, countArgs...).Scan(&total)
	if err != nil {
		return nil, 0, fmt.Errorf("could not get scan count: %w", err)
	}

	// Add pagination
	query += fmt.Sprintf(" LIMIT $%d OFFSET $%d", argIndex, argIndex+1)
	args = append(args, limit, offset)

	// Execute query
	rows, err := d.db.Query(query, args...)
	if err != nil {
		return nil, 0, fmt.Errorf("could not list scans: %w", err)
	}
	defer rows.Close()

	var scans []*Scan
	for rows.Next() {
		scan := &Scan{}
		var startedAt, completedAt sql.NullTime

		err := rows.Scan(
			&scan.ID, &scan.Target, &scan.Type, &scan.Status,
			&scan.Progress, &scan.Options, &startedAt, &completedAt,
			&scan.CreatedAt, &scan.ErrorMessage,
		)

		if err != nil {
			return nil, 0, fmt.Errorf("could not scan row: %w", err)
		}

		if startedAt.Valid {
			scan.StartedAt = &startedAt.Time
		}
		if completedAt.Valid {
			scan.CompletedAt = &completedAt.Time
		}

		scans = append(scans, scan)
	}

	return scans, total, nil
}

// DeleteScan deletes a scan and all its results
func (d *Database) DeleteScan(id string) error {
	query := "DELETE FROM scans WHERE id = ?"

	result, err := d.db.Exec(query, id)
	if err != nil {
		return fmt.Errorf("could not delete scan: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("could not get rows affected: %w", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("scan not found")
	}

	return nil
}

// CreateScanResult creates a new scan result
func (d *Database) CreateScanResult(result *ScanResult) error {
	query := `
		INSERT INTO scan_results (id, scan_id, result_type, data, created_at)
		VALUES (?, ?, ?, ?, ?)
	`

	_, err := d.db.Exec(query, result.ID, result.ScanID, result.ResultType, result.Data, time.Now())
	if err != nil {
		return fmt.Errorf("could not create scan result: %w", err)
	}

	return nil
}

// GetScanResults retrieves all results for a scan
func (d *Database) GetScanResults(scanID string, resultType string) ([]*ScanResult, error) {
	query := `
		SELECT id, scan_id, result_type, data, created_at
		FROM scan_results
		WHERE scan_id = ?
	`
	var args []interface{}
	args = append(args, scanID)

	if resultType != "" {
		query += " AND result_type = ?"
		args = append(args, resultType)
	}

	query += " ORDER BY created_at ASC"

	rows, err := d.db.Query(query, args...)
	if err != nil {
		return nil, fmt.Errorf("could not get scan results: %w", err)
	}
	defer rows.Close()

	var results []*ScanResult
	for rows.Next() {
		result := &ScanResult{}
		err := rows.Scan(&result.ID, &result.ScanID, &result.ResultType, &result.Data, &result.CreatedAt)
		if err != nil {
			return nil, fmt.Errorf("could not scan result row: %w", err)
		}
		results = append(results, result)
	}

	return results, nil
}

// SetConfig sets a configuration value
func (d *Database) SetConfig(key, value string) error {
	query := `
		INSERT OR REPLACE INTO configuration (key, value, updated_at)
		VALUES (?, ?, ?)
	`

	_, err := d.db.Exec(query, key, value, time.Now())
	if err != nil {
		return fmt.Errorf("could not set config: %w", err)
	}

	return nil
}

// GetConfig gets a configuration value
func (d *Database) GetConfig(key string) (string, error) {
	query := "SELECT value FROM configuration WHERE key = ?"

	var value string
	err := d.db.QueryRow(query, key).Scan(&value)
	if err != nil {
		if err == sql.ErrNoRows {
			return "", fmt.Errorf("config key not found")
		}
		return "", fmt.Errorf("could not get config: %w", err)
	}

	return value, nil
}

// GetAllConfig gets all configuration values
func (d *Database) GetAllConfig() (map[string]string, error) {
	query := "SELECT key, value FROM configuration"

	rows, err := d.db.Query(query)
	if err != nil {
		return nil, fmt.Errorf("could not get all config: %w", err)
	}
	defer rows.Close()

	config := make(map[string]string)
	for rows.Next() {
		var key, value string
		err := rows.Scan(&key, &value)
		if err != nil {
			return nil, fmt.Errorf("could not scan config row: %w", err)
		}
		config[key] = value
	}

	return config, nil
}