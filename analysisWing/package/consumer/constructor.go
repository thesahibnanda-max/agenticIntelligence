package consumer

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
)

func NewConsumer(fullPath string, name string) (Consumer, error) {
	file, err := os.Stat(fullPath)
	if err != nil {
		return nil, fmt.Errorf("find queue database: %w", err)
	}
	if file.Size() == 0 {
		return nil, fmt.Errorf("queue database %q is still empty", fullPath)
	}

	extensionDirectory := filepath.Join(filepath.Dir(fullPath), "analysisWing")
	if err := os.MkdirAll(extensionDirectory, 0o700); err != nil {
		return nil, fmt.Errorf("create honker extension directory: %w", err)
	}

	c := &consumer{name: name}
	extensionPath, err := c.extractExtension(runtime.GOOS, runtime.GOARCH, extensionDirectory)
	if err != nil {
		return nil, err
	}

	dsn := fullPath + "?_busy_timeout=5000&_journal_mode=WAL&_synchronous=NORMAL"
	db := sql.OpenDB(newHonkerConnector(dsn, extensionPath))
	db.SetConnMaxLifetime(connectionLifetime)
	if _, err := db.Exec("SELECT honker_bootstrap()"); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("open queue database: %w", err)
	}

	c.db = db
	c.running = make(chan struct{}, 1)
	c.stopCtx, c.stop = context.WithCancel(context.Background())
	c.abortCtx, c.abort = context.WithCancel(context.Background())
	return c, nil
}
