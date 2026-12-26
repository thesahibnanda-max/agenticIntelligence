package repository

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"reflect"
	"strings"
	"time"

	"github.com/glebarez/sqlite"
	"github.com/mattn/go-sqlite3"
	"github.com/thesahibnanda-max/agenticIntelligence/analysisWing/package/utils"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
	"gorm.io/gorm/logger"
	"gorm.io/gorm/schema"
)

type jsonSerializer struct{}

func (jsonSerializer) Scan(ctx context.Context, field *schema.Field, dst reflect.Value, dbValue interface{}) error {
	value := reflect.New(field.FieldType)
	var err error
	switch data := dbValue.(type) {
	case nil:
	case string:
		err = utils.FromStringOrByteArrayIntoObject(data, value.Interface())
	case []byte:
		err = utils.FromStringOrByteArrayIntoObject(data, value.Interface())
	default:
		err = fmt.Errorf("unsupported type %T", dbValue)
	}
	if err != nil {
		return fmt.Errorf("decode column %q: %w", field.DBName, err)
	}
	field.ReflectValueOf(ctx, dst).Set(value.Elem())
	return nil
}

func (jsonSerializer) Value(ctx context.Context, field *schema.Field, dst reflect.Value, fieldValue interface{}) (interface{}, error) {
	data, err := utils.FromObjectToStringOrByteArray[interface{}, string](fieldValue)
	if err != nil {
		return nil, fmt.Errorf("encode column %q: %w", field.DBName, err)
	}
	return data, nil
}

func (r *repository) createFile(fullPath string) error {
	file, err := os.OpenFile(fullPath, os.O_RDWR|os.O_CREATE|os.O_EXCL, 0o600)
	if errors.Is(err, os.ErrExist) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("create database file: %w", err)
	}
	if err := file.Close(); err != nil {
		return fmt.Errorf("close database file: %w", err)
	}
	return nil
}

func (r *repository) open(dsn string, maxConnections int) (*gorm.DB, error) {
	sqlDB, err := sql.Open("sqlite3", dsn)
	if err != nil {
		return nil, fmt.Errorf("open database: %w", err)
	}
	sqlDB.SetMaxOpenConns(maxConnections)
	sqlDB.SetMaxIdleConns(maxConnections)
	if err := r.connect(sqlDB); err != nil {
		_ = sqlDB.Close()
		return nil, fmt.Errorf("open database: %w", err)
	}
	db, err := gorm.Open(sqlite.Dialector{Conn: sqlDB}, &gorm.Config{Logger: logger.Discard})
	if err != nil {
		_ = sqlDB.Close()
		return nil, fmt.Errorf("open database: %w", err)
	}
	return db, nil
}

func (r *repository) connect(sqlDB *sql.DB) error {
	var err error
	for range openAttempts {
		var sqliteErr sqlite3.Error
		if err = sqlDB.Ping(); !errors.As(err, &sqliteErr) || sqliteErr.Code != sqlite3.ErrBusy {
			return err
		}
		time.Sleep(openRetryWait)
	}
	return err
}

func (r *repository) closeDatabase(db *gorm.DB) error {
	sqlDB, err := db.DB()
	if err != nil {
		return fmt.Errorf("get database handle: %w", err)
	}
	if err := sqlDB.Close(); err != nil {
		return fmt.Errorf("close database: %w", err)
	}
	return nil
}

func (r *repository) prepareTables() error {
	createTableQueries := []string{
		`CREATE TABLE facts (
		row_number INTEGER PRIMARY KEY,
		event_id TEXT NOT NULL UNIQUE,
		session_id TEXT NOT NULL,
		parent_session_id TEXT NOT NULL,
		turn_id TEXT NOT NULL,
		agent TEXT NOT NULL,
		agent_id TEXT NOT NULL,
		started_agent_id TEXT NOT NULL,
		project_id TEXT NOT NULL,
		tool TEXT NOT NULL,
		type TEXT NOT NULL,
		target TEXT NOT NULL,
		input_hash TEXT NOT NULL,
		output_hash TEXT NOT NULL,
		started_at_us INTEGER NOT NULL,
		time_taken_ms INTEGER,
		is_successful INTEGER,
		usefulness_percentage INTEGER CHECK (usefulness_percentage BETWEEN 0 AND 100),
		goal TEXT NOT NULL,
		model TEXT NOT NULL,
		effort TEXT NOT NULL,
		only_reads INTEGER NOT NULL,
		input_tokens INTEGER NOT NULL,
		output_tokens INTEGER NOT NULL,
		cache_read_tokens INTEGER NOT NULL,
		cache_write_tokens INTEGER NOT NULL
	) STRICT`,
		`CREATE INDEX idx_facts_session ON facts (session_id, started_at_us, event_id)`,
		`CREATE INDEX idx_facts_project ON facts (project_id, started_at_us)`,
		`CREATE TABLE rejected_events (
		message_hash TEXT PRIMARY KEY,
		event_id TEXT NOT NULL,
		reason TEXT NOT NULL
	) STRICT`,
		`CREATE TABLE pending_sessions (
		session_id TEXT PRIMARY KEY,
		version INTEGER NOT NULL,
		retry_at_ms INTEGER NOT NULL
	) STRICT`,
		`CREATE TABLE sessions (
		session_id TEXT PRIMARY KEY,
		project_ids TEXT NOT NULL,
		first_started_at_us INTEGER NOT NULL,
		last_ended_at_us INTEGER NOT NULL,
		calls INTEGER NOT NULL,
		failed_calls INTEGER NOT NULL,
		scored_calls INTEGER NOT NULL,
		average_usefulness REAL,
		active_ms INTEGER NOT NULL,
		wasted_ms INTEGER NOT NULL,
		subagents INTEGER NOT NULL,
		tools TEXT NOT NULL,
		models TEXT NOT NULL
	) STRICT`,
		`CREATE TABLE tasks (
		session_id TEXT NOT NULL,
		turn_id TEXT NOT NULL,
		agent_id TEXT NOT NULL,
		project_id TEXT NOT NULL,
		model TEXT NOT NULL,
		effort TEXT NOT NULL,
		kind TEXT NOT NULL,
		started_at_us INTEGER NOT NULL,
		calls INTEGER NOT NULL,
		failed_calls INTEGER NOT NULL,
		repeated_calls INTEGER NOT NULL,
		scored_calls INTEGER NOT NULL,
		total_usefulness INTEGER NOT NULL,
		time_ms INTEGER NOT NULL,
		input_tokens INTEGER NOT NULL,
		output_tokens INTEGER NOT NULL,
		cache_read_tokens INTEGER NOT NULL,
		cache_write_tokens INTEGER NOT NULL,
		PRIMARY KEY (session_id, turn_id, agent_id)
	) STRICT, WITHOUT ROWID`,
		`CREATE INDEX idx_tasks_project ON tasks (project_id, model)`,
		`CREATE INDEX idx_sessions_started ON sessions (first_started_at_us)`,
		`CREATE TABLE findings (
		id TEXT PRIMARY KEY,
		rule TEXT NOT NULL,
		session_id TEXT NOT NULL,
		project_id TEXT NOT NULL,
		subject TEXT NOT NULL,
		message TEXT NOT NULL,
		suggestion TEXT NOT NULL,
		wasted_ms INTEGER NOT NULL,
		models TEXT NOT NULL
	) STRICT`,
		`CREATE INDEX idx_findings_session ON findings (session_id, project_id)`,
		`CREATE INDEX idx_findings_project ON findings (project_id)`,
		`CREATE TABLE finding_events (
		finding_id TEXT NOT NULL REFERENCES findings (id) ON DELETE CASCADE,
		event_id TEXT NOT NULL REFERENCES facts (event_id) ON DELETE RESTRICT,
		PRIMARY KEY (finding_id, event_id)
	) STRICT, WITHOUT ROWID`,
		`CREATE TABLE dismissed_findings (finding_id TEXT PRIMARY KEY) STRICT`,
		`CREATE TABLE meta (database_id TEXT NOT NULL) STRICT`,
		fmt.Sprintf(`PRAGMA user_version = %d`, schemaVersion),
	}

	return r.writer.Transaction(func(tx *gorm.DB) error {
		var version, tables int
		if err := tx.Raw("PRAGMA user_version").Scan(&version).Error; err != nil {
			return fmt.Errorf("read database version: %w", err)
		}
		if err := tx.Raw("SELECT COUNT(*) FROM sqlite_master WHERE type = 'table'").Scan(&tables).Error; err != nil {
			return fmt.Errorf("read database tables: %w", err)
		}

		if version == 0 && tables > 0 {
			return fmt.Errorf("file is not an analysis database")
		}
		if version > schemaVersion {
			return fmt.Errorf("analysis database has version %d but this program only knows %d: update the program", version, schemaVersion)
		}
		if version < schemaVersion {
			dismissed := []dismissedFinding{}
			if version > 0 {
				var err error
				if dismissed, err = r.dropTables(tx); err != nil {
					return err
				}
			}
			for _, query := range createTableQueries {
				if err := tx.Exec(query).Error; err != nil {
					return fmt.Errorf("create tables: %w", err)
				}
			}
			if err := tx.Exec("INSERT INTO meta (database_id) VALUES (?)", rand.Text()).Error; err != nil {
				return fmt.Errorf("save database id: %w", err)
			}
			if len(dismissed) > 0 {
				if err := tx.CreateInBatches(dismissed, insertBatch).Error; err != nil {
					return fmt.Errorf("keep dismissed findings: %w", err)
				}
			}
		}

		var databaseID string
		if err := tx.Raw("SELECT database_id FROM meta").Scan(&databaseID).Error; err != nil {
			return fmt.Errorf("read database id: %w", err)
		}
		if databaseID == "" {
			return fmt.Errorf("read database id: not found")
		}
		r.consumerName = "analysisWing-" + databaseID
		return nil
	})
}

func (r *repository) dropTables(tx *gorm.DB) ([]dismissedFinding, error) {
	dismissed := []dismissedFinding{}
	if err := tx.Find(&dismissed).Error; err != nil {
		return nil, fmt.Errorf("read dismissed findings: %w", err)
	}
	var tables []string
	if err := tx.Raw("SELECT name FROM sqlite_master WHERE type = 'table' AND name NOT LIKE 'sqlite_%' ORDER BY name = 'finding_events' DESC").Scan(&tables).Error; err != nil {
		return nil, fmt.Errorf("read database tables: %w", err)
	}
	for _, table := range tables {
		if err := tx.Exec("DROP TABLE ?", clause.Table{Name: table}).Error; err != nil {
			return nil, fmt.Errorf("remove old table %q: %w", table, err)
		}
	}
	return dismissed, nil
}

func (r *repository) limitOrDefault(limit uint) int {
	if limit == 0 {
		return defaultLimit
	}
	return int(limit)
}

func (r *repository) insertFindings(tx *gorm.DB, findings []Finding) error {
	if len(findings) == 0 {
		return nil
	}

	seen := make(map[string]struct{}, len(findings))
	var events []findingEvent
	for i := range findings {
		finding := &findings[i]
		if finding.Rule == "" {
			return fmt.Errorf("finding needs a rule")
		}
		hash := sha256.Sum256([]byte(strings.Join([]string{finding.Rule, finding.SessionID, finding.ProjectID, finding.Subject}, "\x00")))
		finding.ID = hex.EncodeToString(hash[:])
		if _, exists := seen[finding.ID]; exists {
			return fmt.Errorf("rule %q gave two findings for %q", finding.Rule, finding.Subject)
		}
		seen[finding.ID] = struct{}{}
		if finding.Models == nil {
			finding.Models = []string{}
		}
		for _, eventID := range finding.EventIDs {
			events = append(events, findingEvent{FindingID: finding.ID, EventID: eventID})
		}
	}

	if err := tx.CreateInBatches(findings, insertBatch).Error; err != nil {
		return fmt.Errorf("insert findings: %w", err)
	}
	if len(events) == 0 {
		return nil
	}
	if err := tx.Clauses(clause.OnConflict{DoNothing: true}).CreateInBatches(events, insertBatch).Error; err != nil {
		return fmt.Errorf("insert finding events: %w", err)
	}
	return nil
}

func (r *repository) loadEventIDs(tx *gorm.DB, findings []Finding) error {
	if len(findings) == 0 {
		return nil
	}
	ids := make([]string, 0, len(findings))
	positions := make(map[string]int, len(findings))
	for i := range findings {
		findings[i].EventIDs = []string{}
		ids = append(ids, findings[i].ID)
		positions[findings[i].ID] = i
	}

	var events []findingEvent
	if err := tx.
		Joins("JOIN facts ON facts.event_id = finding_events.event_id").
		Where("finding_events.finding_id IN ?", ids).
		Order("facts.started_at_us, facts.event_id").
		Find(&events).Error; err != nil {
		return fmt.Errorf("get events of findings: %w", err)
	}
	for _, event := range events {
		finding := &findings[positions[event.FindingID]]
		finding.EventIDs = append(finding.EventIDs, event.EventID)
	}
	return nil
}
