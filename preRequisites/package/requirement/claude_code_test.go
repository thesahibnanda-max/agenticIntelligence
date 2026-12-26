package requirement

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

func TestVersions(t *testing.T) {
	t.Parallel()
	for output, isAccepted := range map[string]bool{
		"2.1.344 (Claude Code)\n":       false,
		"2.1.345 (Claude Code)\n":       true,
		"2.1.346 (Claude Code)\r\n":     true,
		"2.1.1000 (Claude Code)":        true,
		"2.10.0 (Claude Code)":          true,
		"3.0.0 (Claude Code)":           true,
		"1.9.999 (Claude Code)":         false,
		"2.0.400 (Claude Code)":         false,
		"2.1.99 (Claude Code)":          false,
		"2.1.345-beta.1 (Claude Code)":  false,
		"2.1.346-beta.1 (Claude Code)":  true,
		"2.1.345+build.5 (Claude Code)": true,
	} {
		installed, err := parseClaudeVersion(output)
		if err != nil {
			t.Errorf("%q: %v", output, err)
			continue
		}
		if got := !installed.isOlderThan(minimumClaudeCodeVersion); got != isAccepted {
			t.Errorf("%q: accepted %t", output, got)
		}
	}
	for _, output := range []string{"", "2.1.345", "v2.1.345 (Claude Code)", "Python 3.15.3", "2.1 (Claude Code)", "2.1.345 (Claude Code) extra", "99999999999999999999999.1.1 (Claude Code)"} {
		if installed, err := parseClaudeVersion(output); err == nil {
			t.Errorf("%q: want an error, got %s", output, installed)
		}
	}
}

func newRequirement(t *testing.T) *claudeCodeRequirement {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("needs shell scripts")
	}
	home := t.TempDir()
	t.Setenv("PATH", t.TempDir())
	t.Setenv(claudePathVariable, "")
	return &claudeCodeRequirement{homeDirectory: home, usualLocations: []string{filepath.Join(home, ".local", "bin", "claude")}, timeout: 10 * time.Second}
}

func writeProgram(t *testing.T, path string, script string) string {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("#!/bin/sh\n"+script+"\n"), 0o700); err != nil {
		t.Fatal(err)
	}
	return path
}

func check(t *testing.T, c *claudeCodeRequirement, want string) {
	t.Helper()
	result, err := c.Check(t.Context())
	got := result
	if err != nil {
		got = "ERROR " + err.Error()
	}
	if !strings.Contains(got, want) || strings.HasPrefix(want, "ERROR") != (err != nil) {
		t.Errorf("want %q, got %q", want, got)
	}
}

func TestWhereClaudeIsFound(t *testing.T) {
	c := newRequirement(t)
	check(t, c, "ERROR not found. Install Claude Code, or set AGENTIC_INTELLIGENCE_CLAUDE_PATH")

	writeProgram(t, c.usualLocations[0], "echo '2.1.400 (Claude Code)'")
	check(t, c, "version 2.1.400 is fine")
	writeProgram(t, filepath.Join(os.Getenv("PATH"), "claude"), "echo '2.1.500 (Claude Code)'")
	check(t, c, "version 2.1.500 is fine")

	chosen := writeProgram(t, filepath.Join(c.homeDirectory, "my programs", "claude"), "echo '2.1.600 (Claude Code)'")
	for _, spelling := range []string{chosen, "~/my programs/claude", ` "` + chosen + `" `} {
		t.Setenv(claudePathVariable, spelling)
		check(t, c, "version 2.1.600 is fine")
	}
	for _, wrong := range []string{chosen + "x", filepath.Dir(chosen)} {
		t.Setenv(claudePathVariable, wrong)
		check(t, c, "ERROR AGENTIC_INTELLIGENCE_CLAUDE_PATH points to "+wrong+", but there is no program there")
	}
}

func TestProgramsThatDoNotAnswer(t *testing.T) {
	c := newRequirement(t)
	path := filepath.Join(c.homeDirectory, "claude")
	t.Setenv(claudePathVariable, path)
	c.timeout = time.Second
	for script, want := range map[string]string{
		"echo '2.1.100 (Claude Code)'":         "ERROR version 2.1.100 is too old, 2.1.345 or newer is needed. Run \"claude update\"",
		"echo 'Python 3.15'":                   "ERROR could not read the version",
		"exit 3":                               "exit status 3",
		"/bin/sleep 30":                        "it did not answer within 1s",
		"/bin/sleep 30 & /bin/sleep 30":        "it did not answer within 1s",
		"while :; do echo yes; done":           "it did not answer like Claude Code",
		"echo '2.1.345 (Claude Code)'; exit 1": "exit status 1",
	} {
		writeProgram(t, path, script)
		started := time.Now()
		if !strings.HasPrefix(want, "ERROR") {
			_, err := c.Check(t.Context())
			if err == nil || !strings.Contains(err.Error(), want) || !strings.Contains(err.Error(), claudePathVariable) {
				t.Errorf("%s: want %q, got %v", script, want, err)
			}
		} else {
			check(t, c, want)
		}
		if took := time.Since(started); took > 4*time.Second {
			t.Errorf("%s: took %s", script, took)
		}
	}

	if err := os.WriteFile(path, []byte("not a program"), 0o600); err != nil {
		t.Fatal(err)
	}
	check(t, c, "ERROR could not read the version")
}
