package cache

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/PowerDNS/lmdb-go/lmdb"
	"github.com/eko/gocache/lib/v4/store"
	goCache "github.com/eko/gocache/store/go_cache/v4"
	gocache "github.com/patrickmn/go-cache"
	"github.com/thesahibnanda-max/agenticIntelligence/externalFacingServer/package/utils"
)

const (
	embeddedCacheMaxBytes   = 256 << 20
	embeddedCacheMaxReaders = 1024
)

var openEmbeddedCaches sync.Map

type SetParams[T any] struct {
	Key   string
	Value T
	TTL   time.Duration
}

type Cache[T any] interface {
	Set(ctx context.Context, params SetParams[T]) error
	Get(ctx context.Context, key string) (value T, ok bool, err error)
	Delete(ctx context.Context, key string) error
	Close() error
}

type embeddedCacheItem[T any] struct {
	Value     T          `json:"value"`
	ExpiredAt *time.Time `json:"expired_at"`
}

type embeddedCache[T any] struct {
	lock     sync.RWMutex
	closed   bool
	path     string
	env      *lmdb.Env
	database lmdb.DBI
}

type inmemoryCache[T any] struct {
	cacheStore *goCache.GoCacheStore
}

func NewEmbeddedCache[T any](cacheName string) (Cache[T], error) {
	if strings.TrimSpace(cacheName) == "" || filepath.Base(cacheName) != cacheName {
		return nil, fmt.Errorf("invalid cache name %q", cacheName)
	}
	cacheDirectory, err := os.UserCacheDir()
	if err != nil {
		return nil, fmt.Errorf("find cache directory: %w", err)
	}

	path := filepath.Join(cacheDirectory, "agenticIntelligence", cacheName+".cache")
	if _, alreadyOpen := openEmbeddedCaches.LoadOrStore(path, true); alreadyOpen {
		return nil, fmt.Errorf("cache %q is already open", cacheName)
	}
	c := &embeddedCache[T]{path: path}
	if err := c.open(); err != nil {
		openEmbeddedCaches.Delete(path)
		return nil, fmt.Errorf("open cache %q: %w", cacheName, err)
	}
	return c, nil
}

func NewInmemoryCache[T any]() Cache[T] {
	return &inmemoryCache[T]{
		cacheStore: goCache.NewGoCache(gocache.New(5*time.Minute, 10*time.Minute)),
	}
}

func (c *embeddedCache[T]) Set(ctx context.Context, params SetParams[T]) error {
	if strings.TrimSpace(params.Key) == "" {
		return fmt.Errorf("key cannot be empty")
	}

	item := embeddedCacheItem[T]{Value: params.Value}
	if params.TTL > 0 {
		expiredAt := time.Now().Add(params.TTL)
		item.ExpiredAt = &expiredAt
	}
	byteItem, err := utils.FromObjectToStringOrByteArray[embeddedCacheItem[T], []byte](item)
	if err != nil {
		return fmt.Errorf("encode key %q: %w", params.Key, err)
	}

	if err := c.update(func(txn *lmdb.Txn) error {
		return txn.Put(c.database, []byte(params.Key), byteItem, 0)
	}); err != nil {
		return fmt.Errorf("set key %q: %w", params.Key, err)
	}
	return nil
}

func (c *embeddedCache[T]) Get(ctx context.Context, key string) (value T, ok bool, err error) {
	var zero T
	if strings.TrimSpace(key) == "" {
		return zero, false, fmt.Errorf("key cannot be empty")
	}

	var byteItem []byte
	err = c.view(func(txn *lmdb.Txn) error {
		stored, err := txn.Get(c.database, []byte(key))
		byteItem = stored
		return err
	})
	if lmdb.IsNotFound(err) {
		return zero, false, nil
	}
	if err != nil {
		return zero, false, fmt.Errorf("get key %q: %w", key, err)
	}

	item, err := utils.FromStringOrByteArrayToObject[embeddedCacheItem[T]](byteItem)
	if err != nil {
		return zero, false, fmt.Errorf("decode key %q: %w", key, err)
	}
	if item.ExpiredAt != nil && item.ExpiredAt.Before(time.Now()) {
		return zero, false, nil
	}
	return item.Value, true, nil
}

func (c *embeddedCache[T]) Delete(ctx context.Context, key string) error {
	if strings.TrimSpace(key) == "" {
		return fmt.Errorf("key cannot be empty")
	}

	err := c.update(func(txn *lmdb.Txn) error {
		return txn.Del(c.database, []byte(key), nil)
	})
	if err != nil && !lmdb.IsNotFound(err) {
		return fmt.Errorf("delete key %q: %w", key, err)
	}
	return nil
}

func (c *embeddedCache[T]) Close() error {
	c.lock.Lock()
	defer c.lock.Unlock()
	if c.closed {
		return nil
	}

	c.closed = true
	err := c.env.Close()
	openEmbeddedCaches.Delete(c.path)
	if err != nil {
		return fmt.Errorf("close cache: %w", err)
	}
	return nil
}

func (c *inmemoryCache[T]) Set(ctx context.Context, params SetParams[T]) error {
	if strings.TrimSpace(params.Key) == "" {
		return fmt.Errorf("key cannot be empty")
	}
	if params.TTL > 0 {
		return c.cacheStore.Set(ctx, params.Key, params.Value, store.WithExpiration(params.TTL))
	}
	return c.cacheStore.Set(ctx, params.Key, params.Value)
}

func (c *inmemoryCache[T]) Get(ctx context.Context, key string) (value T, ok bool, err error) {
	var zero T
	if strings.TrimSpace(key) == "" {
		return zero, false, fmt.Errorf("key cannot be empty")
	}

	stored, err := c.cacheStore.Get(ctx, key)
	if _, ok := errors.AsType[*store.NotFound](err); ok {
		return zero, false, nil
	}
	if err != nil {
		return zero, false, fmt.Errorf("get key %q: %w", key, err)
	}
	result, ok := stored.(T)
	if !ok {
		return zero, false, fmt.Errorf("key %q holds a %T", key, stored)
	}
	return result, true, nil
}

func (c *inmemoryCache[T]) Delete(ctx context.Context, key string) error {
	if strings.TrimSpace(key) == "" {
		return fmt.Errorf("key cannot be empty")
	}
	return c.cacheStore.Delete(ctx, key)
}

func (c *inmemoryCache[T]) Close() error {
	return nil
}
