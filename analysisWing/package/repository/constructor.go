package repository

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"gorm.io/gorm/schema"
)

func NewRepository(fullPath string) (Repository, error) {
	if err := os.MkdirAll(filepath.Dir(fullPath), 0o700); err != nil {
		return nil, fmt.Errorf("create database directory: %w", err)
	}

	r := &repository{}
	if err := r.createFile(fullPath); err != nil {
		return nil, err
	}

	schema.RegisterSerializer("json", jsonSerializer{})
	writer, err := r.open(fullPath+"?_foreign_keys=on&_busy_timeout=5000&_journal_mode=WAL&_synchronous=FULL&_txlock=immediate", 1)
	if err != nil {
		return nil, err
	}
	r.writer = writer
	if err := r.prepareTables(); err != nil {
		return nil, errors.Join(err, r.closeDatabase(writer))
	}
	if err := r.prepareExploration(); err != nil {
		return nil, errors.Join(err, r.closeDatabase(writer))
	}

	reader, err := r.open(fullPath+"?_busy_timeout=5000&_query_only=true", maxReaders)
	if err != nil {
		return nil, errors.Join(err, r.closeDatabase(writer))
	}
	r.reader = reader
	return r, nil
}

func (r *repository) ConsumerName() string {
	return r.consumerName
}

func (r *repository) Close() error {
	return errors.Join(r.closeDatabase(r.reader), r.closeDatabase(r.writer))
}
