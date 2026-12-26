package repository

import (
	"database/sql"
	"fmt"
	"runtime"

	"github.com/chigopher/pathlib"
	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/schema"
)

func NewRepository(fullPath string) (Repository, error) {
	createTableQueries := []string{
		`CREATE TABLE IF NOT EXISTS projects (
		id VARCHAR(255) PRIMARY KEY,
		name VARCHAR(255) NOT NULL,
		normalized_name VARCHAR(255) NOT NULL UNIQUE,
		description TEXT NOT NULL,
		directories_of_interest TEXT NOT NULL,
		git_remote_urls_of_interest TEXT NOT NULL,
		created_at TEXT NOT NULL,
		updated_at TEXT NOT NULL
	)`,
		`CREATE TABLE IF NOT EXISTS events (
		id VARCHAR(255) PRIMARY KEY,
		session_id VARCHAR(255) NOT NULL,
		parent_session_id VARCHAR(255) NOT NULL DEFAULT '',
		agent VARCHAR(255) NOT NULL,
		project_id VARCHAR(255),
		working_directory TEXT NOT NULL,
		agent_id VARCHAR(255) NOT NULL,
		turn_id VARCHAR(255) NOT NULL,
		type VARCHAR(255) NOT NULL,
		name VARCHAR(255) NOT NULL,
		external_id VARCHAR(255) NOT NULL,
		input TEXT NOT NULL,
		output TEXT,
		time_taken_ms INTEGER,
		is_successful BOOLEAN,
		initial_remarks TEXT NOT NULL,
		final_remarks TEXT NOT NULL,
		usefulness_percentage INTEGER CHECK (usefulness_percentage BETWEEN 0 AND 100),
		goal TEXT NOT NULL,
		model VARCHAR(255) NOT NULL,
		effort VARCHAR(255) NOT NULL,
		input_tokens INTEGER NOT NULL,
		output_tokens INTEGER NOT NULL,
		cache_read_tokens INTEGER NOT NULL,
		cache_write_tokens INTEGER NOT NULL,
		cost_usd REAL NOT NULL,
		started_at TEXT NOT NULL,
		created_at TEXT NOT NULL,
		updated_at TEXT NOT NULL,
		status VARCHAR(255) NOT NULL,
		FOREIGN KEY (project_id) REFERENCES projects(id) ON DELETE RESTRICT
	)`,
		`CREATE INDEX IF NOT EXISTS idx_events_project_id ON events (project_id, id)`,
		`CREATE INDEX IF NOT EXISTS idx_events_without_project ON events (session_id) WHERE project_id IS NULL`,
		`CREATE INDEX IF NOT EXISTS idx_events_session_id ON events (session_id, id)`,
		`CREATE INDEX IF NOT EXISTS idx_events_parent_session_id ON events (parent_session_id, id)`,
		`CREATE UNIQUE INDEX IF NOT EXISTS idx_events_external_id ON events (session_id, external_id) WHERE external_id <> ''`,
		`CREATE UNIQUE INDEX IF NOT EXISTS idx_events_model_response ON events (agent, external_id) WHERE type = 'MODEL_RESPONSE'`,
	}

	path := pathlib.NewPath(fullPath)
	dirExists, err := path.Parent().DirExists()
	if err != nil {
		return nil, fmt.Errorf("check database directory: %w", err)
	}
	if !dirExists {
		return nil, fmt.Errorf("database directory %q does not exist", path.Parent().String())
	}

	r := &repository{}
	extensionPath, err := r.extractExtension(runtime.GOOS, runtime.GOARCH, path.Parent().String())
	if err != nil {
		return nil, err
	}

	schema.RegisterSerializer("json", jsonSerializer{})
	dsn := path.String() + "?_foreign_keys=on&_busy_timeout=5000&_journal_mode=WAL&_txlock=immediate"
	sqlDB := sql.OpenDB(newHonkerConnector(dsn, extensionPath))
	db, err := gorm.Open(sqlite.Dialector{Conn: sqlDB}, &gorm.Config{})
	if err != nil {
		_ = sqlDB.Close()
		return nil, fmt.Errorf("open database: %w", err)
	}

	for _, query := range createTableQueries {
		if err := db.Exec(query).Error; err != nil {
			_ = sqlDB.Close()
			return nil, fmt.Errorf("create tables: %w", err)
		}
	}
	if err := db.Exec("SELECT honker_bootstrap()").Error; err != nil {
		_ = sqlDB.Close()
		return nil, fmt.Errorf("set up queue: %w", err)
	}

	r.db = db
	return r, nil
}

func (r *repository) Close() error {
	sqlDB, err := r.db.DB()
	if err != nil {
		return fmt.Errorf("get database handle: %w", err)
	}
	if err := sqlDB.Close(); err != nil {
		return fmt.Errorf("close database: %w", err)
	}
	return nil
}
