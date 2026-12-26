package usage

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"time"

	"github.com/gofrs/flock"
	"github.com/thesahibnanda-max/agenticIntelligence/hookRegistration/package/utils"
)

const lockRetryDelay = 10 * time.Millisecond

type Store interface {
	Lock(ctx context.Context, sessionID string) (unlock func(), isLocked bool, err error)
	Exists(sessionID string) bool
	Load(sessionID string) (session Session, exists bool, err error)
	Save(session Session) error
	Forget(sessionID string) error
	Sessions() ([]Session, error)
}

type store struct {
	directory string
}

func NewStore(directory string) Store {
	return &store{directory: directory}
}

func (s *store) Lock(ctx context.Context, sessionID string) (unlock func(), isLocked bool, err error) {
	directory := filepath.Join(s.directory, "locks")
	if err := os.MkdirAll(directory, 0o700); err != nil {
		return nil, false, fmt.Errorf("create lock folder: %w", err)
	}
	lock := flock.New(filepath.Join(directory, s.name(sessionID)[:2]+".lock"), flock.SetPermissions(0o600))
	isLocked, err = lock.TryLockContext(ctx, lockRetryDelay)
	if errors.Is(err, context.DeadlineExceeded) || errors.Is(err, context.Canceled) {
		return nil, false, nil
	}
	if err != nil {
		return nil, false, fmt.Errorf("lock usage of session: %w", err)
	}
	return func() { _ = lock.Close() }, isLocked, nil
}

func (s *store) Exists(sessionID string) bool {
	_, err := os.Stat(s.path(sessionID))
	return err == nil
}

func (s *store) Load(sessionID string) (session Session, exists bool, err error) {
	content, err := os.ReadFile(s.path(sessionID))
	if errors.Is(err, os.ErrNotExist) {
		return Session{}, false, nil
	}
	if err != nil {
		return Session{}, false, fmt.Errorf("read usage of session: %w", err)
	}
	session, err = utils.FromStringOrByteArrayToObject[Session](content)
	if err != nil || session.SessionID != sessionID || session.Since.IsZero() {
		return Session{}, false, nil
	}
	if session.Logs == nil {
		session.Logs = map[string]Log{}
	}
	return session, true, nil
}

func (s *store) Save(session Session) error {
	session.UpdatedAt = time.Now().UTC()
	content, err := utils.FromObjectToStringOrByteArray[Session, []byte](session)
	if err != nil {
		return fmt.Errorf("encode usage of session: %w", err)
	}
	if err := os.MkdirAll(s.directory, 0o700); err != nil {
		return fmt.Errorf("create usage folder: %w", err)
	}
	temporary, err := os.CreateTemp(s.directory, "session.*.tmp")
	if err != nil {
		return fmt.Errorf("create usage file: %w", err)
	}
	defer os.Remove(temporary.Name())
	_, writeErr := temporary.Write(content)
	if err := errors.Join(writeErr, temporary.Close()); err != nil {
		return fmt.Errorf("write usage of session: %w", err)
	}
	if err := os.Rename(temporary.Name(), s.path(session.SessionID)); err != nil {
		return fmt.Errorf("save usage of session: %w", err)
	}
	return nil
}

func (s *store) Forget(sessionID string) error {
	if err := os.Remove(s.path(sessionID)); err != nil && !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("forget usage of session: %w", err)
	}
	return nil
}

func (s *store) Sessions() ([]Session, error) {
	paths, err := filepath.Glob(filepath.Join(s.directory, "*.json"))
	if err != nil {
		return nil, fmt.Errorf("list usage of sessions: %w", err)
	}
	sessions := make([]Session, 0, len(paths))
	for _, path := range paths {
		content, err := os.ReadFile(path)
		if err != nil {
			continue
		}
		session, err := utils.FromStringOrByteArrayToObject[Session](content)
		if err == nil && s.path(session.SessionID) == path {
			sessions = append(sessions, session)
		}
	}
	slices.SortFunc(sessions, func(a, b Session) int { return b.UpdatedAt.Compare(a.UpdatedAt) })
	return sessions, nil
}

func (s *store) path(sessionID string) string {
	return filepath.Join(s.directory, s.name(sessionID)+".json")
}

func (s *store) name(sessionID string) string {
	hash := sha256.Sum256([]byte(sessionID))
	return hex.EncodeToString(hash[:])
}
