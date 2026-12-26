package cache

import (
	"fmt"
	"os"

	"github.com/PowerDNS/lmdb-go/lmdb"
)

func (c *embeddedCache[T]) open() error {
	if err := os.MkdirAll(c.path, 0o700); err != nil {
		return fmt.Errorf("create directory: %w", err)
	}
	env, err := lmdb.NewEnv()
	if err != nil {
		return err
	}
	if err := c.setUp(env); err != nil {
		_ = env.Close()
		return err
	}
	c.env = env
	return nil
}

func (c *embeddedCache[T]) setUp(env *lmdb.Env) error {
	if err := env.SetMapSize(embeddedCacheMaxBytes); err != nil {
		return err
	}
	if err := env.SetMaxReaders(embeddedCacheMaxReaders); err != nil {
		return err
	}
	if err := env.Open(c.path, lmdb.NoMetaSync, 0o600); err != nil {
		return err
	}
	if _, err := env.ReaderCheck(); err != nil {
		return err
	}
	return env.Update(func(txn *lmdb.Txn) error {
		database, err := txn.OpenRoot(0)
		c.database = database
		return err
	})
}

func (c *embeddedCache[T]) view(operation lmdb.TxnOp) error {
	c.lock.RLock()
	defer c.lock.RUnlock()
	if c.closed {
		return fmt.Errorf("cache is closed")
	}
	return c.env.View(operation)
}

func (c *embeddedCache[T]) update(operation lmdb.TxnOp) error {
	c.lock.RLock()
	defer c.lock.RUnlock()
	if c.closed {
		return fmt.Errorf("cache is closed")
	}
	return c.env.Update(operation)
}
