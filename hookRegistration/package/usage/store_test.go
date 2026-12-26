package usage

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func lock(t *testing.T, s Store, sessionID string, wait time.Duration) (func(), bool) {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), wait)
	defer cancel()
	unlock, isLocked, err := s.Lock(ctx, sessionID)
	if err != nil {
		t.Fatal(err)
	}
	return unlock, isLocked
}

func TestSessionsAreKept(t *testing.T) {
	t.Parallel()
	directory := filepath.Join(t.TempDir(), "usage")
	s := NewStore(directory)
	if _, exists, err := s.Load("a"); exists || err != nil || s.Exists("a") {
		t.Fatalf("got %t %v", exists, err)
	}
	since := time.Now().UTC().Truncate(time.Millisecond)
	for _, id := range []string{"a", "../../b", "a"} {
		if err := s.Save(Session{SessionID: id, Since: since, Logs: map[string]Log{"x": {TurnID: "t"}}}); err != nil {
			t.Fatal(err)
		}
		time.Sleep(2 * time.Millisecond)
	}
	session, exists, err := s.Load("../../b")
	if err != nil || !exists || !session.Since.Equal(since) || session.Logs["x"].TurnID != "t" || session.UpdatedAt.IsZero() {
		t.Errorf("got %+v %t %v", session, exists, err)
	}
	if err := os.WriteFile(filepath.Join(directory, "other.json"), []byte(`{"session_id":"c"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if sessions, err := s.Sessions(); err != nil || len(sessions) != 2 || sessions[0].SessionID != "a" {
		t.Errorf("want the newest first, got %+v %v", sessions, err)
	}
	if err := os.WriteFile(filepath.Join(directory, s.(*store).name("a")+".json"), []byte(`{"session_`), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, exists, err := s.Load("a"); exists || err != nil {
		t.Errorf("a broken file counts as missing, got %t %v", exists, err)
	}
	for range 2 {
		if err := s.Forget("a"); err != nil {
			t.Error(err)
		}
	}
	if leftovers, _ := filepath.Glob(filepath.Join(directory, "*.tmp")); len(leftovers) != 0 || s.Exists("a") {
		t.Errorf("got %v", leftovers)
	}
}

func TestLocks(t *testing.T) {
	t.Parallel()
	s := NewStore(t.TempDir())
	unlock, isLocked := lock(t, s, "a", time.Second)
	if !isLocked {
		t.Fatal("want a lock")
	}
	if _, isLocked := lock(t, s, "a", 50*time.Millisecond); isLocked {
		t.Error("the same session was locked twice")
	}
	time.AfterFunc(100*time.Millisecond, unlock)
	if unlock, isLocked := lock(t, s, "a", 2*time.Second); !isLocked {
		t.Error("want the lock once it is free")
	} else {
		unlock()
	}
}

func TestLockOfACrashedHookIsReleased(t *testing.T) {
	if directory := os.Getenv("TEST_LOCK_DIRECTORY"); directory != "" {
		if _, isLocked := lock(t, NewStore(directory), "a", time.Second); isLocked {
			_, _ = os.Stdout.WriteString("locked\n")
		}
		time.Sleep(time.Minute)
		return
	}
	t.Parallel()
	directory := t.TempDir()
	command := exec.Command(os.Args[0], "-test.run=^TestLockOfACrashedHookIsReleased$")
	command.Env = append(os.Environ(), "TEST_LOCK_DIRECTORY="+directory)
	output, err := command.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := command.Start(); err != nil {
		t.Fatal(err)
	}
	answer := make([]byte, 7)
	if _, err := output.Read(answer); err != nil || !strings.HasPrefix(string(answer), "locked") {
		t.Fatalf("got %q %v", answer, err)
	}
	if _, isLocked := lock(t, NewStore(directory), "a", 50*time.Millisecond); isLocked {
		t.Error("the other program holds the lock")
	}
	if err := command.Process.Kill(); err != nil {
		t.Fatal(err)
	}
	_ = command.Wait()
	if _, isLocked := lock(t, NewStore(directory), "a", 2*time.Second); !isLocked {
		t.Error("the lock was not released")
	}
}
