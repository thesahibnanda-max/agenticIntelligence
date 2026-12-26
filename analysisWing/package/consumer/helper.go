package consumer

import (
	"bytes"
	"context"
	"database/sql/driver"
	"embed"
	"fmt"
	"log"
	"os"
	"path"
	"path/filepath"
	"runtime/debug"
	"time"

	"github.com/mattn/go-sqlite3"
	"github.com/thesahibnanda-max/agenticIntelligence/analysisWing/package/utils"
)

//go:embed extensions
var extensionFiles embed.FS

var extensionNames = map[string]string{
	"darwin_arm64":  "libhonker_ext.dylib",
	"darwin_amd64":  "libhonker_ext.dylib",
	"linux_arm64":   "libhonker_ext.so",
	"linux_amd64":   "libhonker_ext.so",
	"windows_amd64": "honker_ext.dll",
}

type streamEvent struct {
	Offset  int64  `json:"offset"`
	Payload string `json:"payload"`
}

type honkerConnector struct {
	driver *sqlite3.SQLiteDriver
	dsn    string
}

func newHonkerConnector(dsn string, extensionPath string) *honkerConnector {
	return &honkerConnector{
		dsn: dsn,
		driver: &sqlite3.SQLiteDriver{
			ConnectHook: func(conn *sqlite3.SQLiteConn) error {
				return conn.LoadExtension(extensionPath, "sqlite3_honkerext_init")
			},
		},
	}
}

func (c *honkerConnector) Connect(context.Context) (driver.Conn, error) {
	return c.driver.Open(c.dsn)
}

func (c *honkerConnector) Driver() driver.Driver {
	return c.driver
}

func (c *consumer) extractExtension(goos string, goarch string, directory string) (string, error) {
	platform := goos + "_" + goarch
	name, ok := extensionNames[platform]
	if !ok {
		return "", fmt.Errorf("honker extension is not available for %s", platform)
	}
	content, err := extensionFiles.ReadFile(path.Join("extensions", platform, name))
	if err != nil {
		return "", fmt.Errorf("read honker extension: %w", err)
	}

	target, err := filepath.Abs(filepath.Join(directory, name))
	if err != nil {
		return "", fmt.Errorf("resolve honker extension path: %w", err)
	}
	if existing, err := os.ReadFile(target); err == nil && bytes.Equal(existing, content) {
		return target, nil
	}

	temporary, err := os.CreateTemp(directory, name+".*.tmp")
	if err != nil {
		return "", fmt.Errorf("create honker extension file: %w", err)
	}
	defer os.Remove(temporary.Name())
	if _, err := temporary.Write(content); err != nil {
		_ = temporary.Close()
		return "", fmt.Errorf("write honker extension: %w", err)
	}
	if err := temporary.Close(); err != nil {
		return "", fmt.Errorf("close honker extension file: %w", err)
	}
	if err := os.Rename(temporary.Name(), target); err != nil {
		return "", fmt.Errorf("save honker extension: %w", err)
	}
	return target, nil
}

func (c *consumer) readEvents() ([]streamEvent, error) {
	var data string
	if err := c.db.QueryRow("SELECT honker_stream_read_since(?, honker_stream_get_offset(?, ?), ?)", topic, c.name, topic, batchSize).Scan(&data); err != nil {
		return nil, err
	}
	events, err := utils.FromStringOrByteArrayToObject[[]streamEvent](data)
	if err != nil {
		return nil, fmt.Errorf("decode events: %w", err)
	}
	return events, nil
}

func (c *consumer) savePosition(position int64) error {
	var saved int64
	return c.db.QueryRow("SELECT honker_stream_save_offset(?, ?, ?)", c.name, topic, position).Scan(&saved)
}

func (c *consumer) handle(ctx context.Context, message []byte, fn func(ctx context.Context, message []byte) error) (err error) {
	defer func() {
		if recovered := recover(); recovered != nil {
			err = fmt.Errorf("panic: %v\n%s", recovered, debug.Stack())
		}
	}()
	return fn(ctx, message)
}

func (c *consumer) retry(ctx context.Context, action string, fn func() error) bool {
	delay := firstRetryDelay
	for attempt := 1; ; attempt++ {
		err := fn()
		if err == nil {
			if attempt > 1 {
				log.Printf("consumer: %s worked on attempt %d", action, attempt)
			}
			return true
		}
		if ctx.Err() != nil {
			log.Printf("consumer: %s failed while stopping: %v", action, err)
			return false
		}
		log.Printf("consumer: %s failed on attempt %d, trying again in %s: %v", action, attempt, delay, err)
		if !c.wait(ctx, delay) {
			return false
		}
		delay = min(delay*2, maxRetryDelay)
	}
}

func (c *consumer) wait(ctx context.Context, duration time.Duration) bool {
	select {
	case <-ctx.Done():
		return false
	case <-time.After(duration):
		return true
	}
}
