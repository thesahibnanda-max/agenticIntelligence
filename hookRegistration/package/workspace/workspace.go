package workspace

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

const (
	ProgramName = "agenticintelligence-hook"
	maxLogBytes = 256 << 10
)

type Workspace struct {
	Directory string
}

func NewWorkspace(homeDirectory string) Workspace {
	return Workspace{Directory: filepath.Join(homeDirectory, "agenticIntelligence")}
}

func (w Workspace) MappingPath() string {
	return filepath.Join(w.Directory, "session-project-mapping.json")
}

func (w Workspace) ScoresDirectory() string {
	return filepath.Join(w.Directory, "scores")
}

func (w Workspace) IgnorePath() string {
	return filepath.Join(w.Directory, "ignore.json")
}

func (w Workspace) BackupDirectory() string {
	return filepath.Join(w.Directory, "backups")
}

func (w Workspace) UsageDirectory() string {
	return filepath.Join(w.Directory, "usage")
}

func (w Workspace) LogPath() string {
	return filepath.Join(w.Directory, "logs", "hooks.log")
}

func (w Workspace) ProgramPath() string {
	name := ProgramName
	if runtime.GOOS == "windows" {
		name += ".exe"
	}
	return filepath.Join(w.Directory, "bin", name)
}

func (w Workspace) IsProgram(path string) bool {
	return strings.TrimSuffix(filepath.Base(path), ".exe") == ProgramName
}

func (w Workspace) IsProgramInstalled(source string) (bool, error) {
	content, err := os.ReadFile(source)
	if err != nil {
		return false, fmt.Errorf("read hook program: %w", err)
	}
	info, err := os.Stat(w.ProgramPath())
	if err != nil || (runtime.GOOS != "windows" && info.Mode().Perm()&0o100 == 0) {
		return false, nil
	}
	installed, err := os.ReadFile(w.ProgramPath())
	return err == nil && bytes.Equal(installed, content), nil
}

func (w Workspace) InstallProgram(source string) error {
	isInstalled, err := w.IsProgramInstalled(source)
	if err != nil || isInstalled {
		return err
	}
	target := w.ProgramPath()
	content, err := os.ReadFile(source)
	if err != nil {
		return fmt.Errorf("read hook program: %w", err)
	}

	if err := os.MkdirAll(filepath.Dir(target), 0o700); err != nil {
		return fmt.Errorf("create hook program folder: %w", err)
	}
	temporary, err := os.CreateTemp(filepath.Dir(target), ProgramName+".*.tmp")
	if err != nil {
		return fmt.Errorf("create hook program: %w", err)
	}
	defer os.Remove(temporary.Name())
	_, writeErr := temporary.Write(content)
	if err := errors.Join(writeErr, temporary.Close(), os.Chmod(temporary.Name(), 0o700)); err != nil {
		return fmt.Errorf("write hook program: %w", err)
	}

	err = os.Rename(temporary.Name(), target)
	if err != nil && runtime.GOOS == "windows" {
		old := target + ".old"
		_ = os.Remove(old)
		if err = os.Rename(target, old); err == nil {
			err = os.Rename(temporary.Name(), target)
		}
	}
	if err != nil {
		return fmt.Errorf("save hook program: %w", err)
	}
	return nil
}

func (w Workspace) Log(message string) {
	path := w.LogPath()
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return
	}
	if info, err := os.Stat(path); err == nil && info.Size() > maxLogBytes {
		_ = os.Rename(path, path+".old")
	}
	file, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
	if err != nil {
		return
	}
	defer file.Close()
	_, _ = fmt.Fprintf(file, "%s %s\n", time.Now().UTC().Format(time.RFC3339), strings.ReplaceAll(message, "\n", " | "))
}
