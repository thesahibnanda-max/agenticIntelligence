package requirement

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

func (c *claudeCodeRequirement) findUsualLocations() []string {
	if runtime.GOOS == "windows" {
		return []string{
			filepath.Join(c.homeDirectory, ".local", "bin", "claude.exe"),
			filepath.Join(os.Getenv("APPDATA"), "npm", "claude.cmd"),
		}
	}
	return []string{
		filepath.Join(c.homeDirectory, ".local", "bin", "claude"),
		filepath.Join(c.homeDirectory, ".claude", "local", "claude"),
		"/opt/homebrew/bin/claude",
		"/usr/local/bin/claude",
	}
}

func (c *claudeCodeRequirement) findProgram() (string, error) {
	if chosen := strings.Trim(strings.TrimSpace(os.Getenv(claudePathVariable)), `"'`); chosen != "" {
		if chosen == "~" || strings.HasPrefix(chosen, "~/") || strings.HasPrefix(chosen, `~\`) {
			chosen = filepath.Join(c.homeDirectory, chosen[1:])
		}
		path, err := filepath.Abs(chosen)
		if err != nil {
			return "", fmt.Errorf("%s has the path %q, which cannot be used: %w", claudePathVariable, chosen, err)
		}
		if !c.isFile(path) {
			return "", fmt.Errorf("%s points to %s, but there is no program there. Correct it and run this again", claudePathVariable, path)
		}
		return path, nil
	}

	if program, err := exec.LookPath("claude"); err == nil {
		return program, nil
	}
	for _, location := range c.usualLocations {
		if c.isFile(location) {
			return location, nil
		}
	}
	return "", fmt.Errorf("not found. Install Claude Code, or set %s to your claude program and run this again. With only the VS Code extension, look in %s", claudePathVariable,
		filepath.Join(c.homeDirectory, ".vscode", "extensions", "anthropic.claude-code-<version>", "resources", "native-binary"))
}

func (c *claudeCodeRequirement) isFile(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.Mode().IsRegular()
}

func (c *claudeCodeRequirement) readVersion(ctx context.Context, program string) (version, error) {
	ctx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()

	command := exec.CommandContext(ctx, program, "--version")
	command.WaitDelay = time.Second
	output, err := command.StdoutPipe()
	if err != nil {
		return version{}, err
	}
	if err := command.Start(); err != nil {
		return version{}, errors.Unwrap(err)
	}
	context.AfterFunc(ctx, func() { _ = output.Close() })
	content, readErr := io.ReadAll(io.LimitReader(output, maxVersionBytes+1))
	if len(content) > maxVersionBytes {
		cancel()
		_ = command.Wait()
		return version{}, fmt.Errorf("it did not answer like Claude Code")
	}
	waitErr := command.Wait()
	if errors.Is(ctx.Err(), context.DeadlineExceeded) {
		return version{}, fmt.Errorf("it did not answer within %s", c.timeout)
	}
	if err := errors.Join(readErr, waitErr); err != nil {
		return version{}, err
	}
	return parseClaudeVersion(string(content))
}
