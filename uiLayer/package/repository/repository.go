package repository

import (
	"context"
	"crypto/rand"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"sync"

	"github.com/thesahibnanda-max/agenticIntelligence/uiLayer/package/utils"
)

const maxFunnels = 200

type Repository interface {
	GetFunnels(ctx context.Context) ([]Funnel, error)
	SaveFunnel(ctx context.Context, funnel Funnel) (Funnel, error)
	RemoveFunnel(ctx context.Context, id string) (removed bool, err error)
}

type repository struct {
	path  string
	mutex sync.Mutex
}

func NewRepository(path string) (Repository, error) {
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return nil, fmt.Errorf("create ui directory: %w", err)
	}
	return &repository{path: path}, nil
}

func (r *repository) GetFunnels(context.Context) ([]Funnel, error) {
	r.mutex.Lock()
	defer r.mutex.Unlock()
	return r.read()
}

func (r *repository) SaveFunnel(_ context.Context, funnel Funnel) (Funnel, error) {
	r.mutex.Lock()
	defer r.mutex.Unlock()
	funnels, err := r.read()
	if err != nil {
		return Funnel{}, err
	}
	position := slices.IndexFunc(funnels, func(saved Funnel) bool { return saved.ID == funnel.ID && funnel.ID != "" })
	if position < 0 {
		if len(funnels) >= maxFunnels {
			return Funnel{}, fmt.Errorf("at most %d funnels can be saved", maxFunnels)
		}
		funnel.ID = rand.Text()
		funnels = append(funnels, funnel)
	} else {
		funnels[position] = funnel
	}
	return funnel, r.write(funnels)
}

func (r *repository) RemoveFunnel(_ context.Context, id string) (removed bool, err error) {
	r.mutex.Lock()
	defer r.mutex.Unlock()
	funnels, err := r.read()
	if err != nil {
		return false, err
	}
	kept := slices.DeleteFunc(slices.Clone(funnels), func(funnel Funnel) bool { return funnel.ID == id })
	if len(kept) == len(funnels) {
		return false, nil
	}
	return true, r.write(kept)
}

func (r *repository) read() ([]Funnel, error) {
	content, err := os.ReadFile(r.path)
	if os.IsNotExist(err) {
		return []Funnel{}, nil
	}
	if err != nil {
		return nil, fmt.Errorf("read saved funnels: %w", err)
	}
	funnels, err := utils.FromStringOrByteArrayToObject[[]Funnel](content)
	if err != nil {
		return nil, fmt.Errorf("decode saved funnels in %s: %w", r.path, err)
	}
	return funnels, nil
}

func (r *repository) write(funnels []Funnel) error {
	content, err := utils.FromObjectToStringOrByteArray[[]Funnel, []byte](funnels)
	if err != nil {
		return fmt.Errorf("encode funnels: %w", err)
	}
	temporary, err := os.CreateTemp(filepath.Dir(r.path), "funnels.*.tmp")
	if err != nil {
		return fmt.Errorf("create funnels file: %w", err)
	}
	defer func() { _ = os.Remove(temporary.Name()) }()
	if _, err := temporary.Write(content); err != nil {
		_ = temporary.Close()
		return fmt.Errorf("write funnels: %w", err)
	}
	if err := temporary.Sync(); err != nil {
		_ = temporary.Close()
		return fmt.Errorf("write funnels: %w", err)
	}
	if err := temporary.Close(); err != nil {
		return fmt.Errorf("close funnels file: %w", err)
	}
	if err := os.Rename(temporary.Name(), r.path); err != nil {
		return fmt.Errorf("save funnels: %w", err)
	}
	return nil
}
