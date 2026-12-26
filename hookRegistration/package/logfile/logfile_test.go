package logfile

import (
	"context"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

func write(t *testing.T, path string, content string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
}

func readAll(t *testing.T, path string, position Position) ([]string, ReadResult) {
	t.Helper()
	lines := []string{}
	result, err := Read(t.Context(), ReadParams{Path: path, Position: position, Handle: func(line []byte) bool {
		lines = append(lines, strings.TrimSuffix(string(line), "\n"))
		return true
	}})
	if err != nil {
		t.Fatal(err)
	}
	return lines, result
}

func TestOnlyCompleteNewLinesAreRead(t *testing.T) {
	t.Parallel()
	path := filepath.Join(t.TempDir(), "log")
	write(t, path, "one\ntwo\nthr")
	lines, first := readAll(t, path, Position{})
	if !slices.Equal(lines, []string{"one", "two"}) || first.HasMore || first.WasReplaced || !HasMore(path, first.Position) {
		t.Fatalf("got %q %+v", lines, first)
	}
	if lines, again := readAll(t, path, first.Position); len(lines) != 0 || again.Position.Offset != first.Position.Offset {
		t.Errorf("got %q %+v", lines, again)
	}
	write(t, path, "one\ntwo\nthree\n\nfive\n")
	lines, second := readAll(t, path, first.Position)
	if !slices.Equal(lines, []string{"three", "", "five"}) || second.WasReplaced || HasMore(path, second.Position) {
		t.Errorf("got %q %+v", lines, second)
	}
}

func TestReplacedFilesAreReadAgain(t *testing.T) {
	t.Parallel()
	path := filepath.Join(t.TempDir(), "log")
	original := "first line\nsecond line\n"
	write(t, path, original)
	_, before := readAll(t, path, Position{})
	for name, content := range map[string]string{
		"shorter":             "first line\n",
		"empty":               "",
		"other start":         "other line\nsecond line\nthird line\n",
		"other line lengths":  "first line\nsecond line is longer now\n",
		"same start, no line": "first line\nsecond linE and more\n",
	} {
		write(t, path, content)
		lines, result := readAll(t, path, before.Position)
		if want := strings.Count(content, "\n"); !result.WasReplaced || len(lines) != want {
			t.Errorf("%s: got %q %+v", name, lines, result)
		}
	}
	sameSize := strings.Replace(original, "second", "2ndone", 1)
	write(t, path, sameSize)
	if err := os.Chtimes(path, time.Time{}, time.Now().Add(time.Second)); err != nil {
		t.Fatal(err)
	}
	if lines, result := readAll(t, path, before.Position); !HasMore(path, before.Position) || !result.WasReplaced || len(lines) != 2 {
		t.Errorf("same size: got %q %+v", lines, result)
	}
	write(t, path, original+"third line\n")
	if lines, result := readAll(t, path, before.Position); result.WasReplaced || !slices.Equal(lines, []string{"third line"}) {
		t.Errorf("a longer file is the same file, got %q %+v", lines, result)
	}
	for _, broken := range []Position{{Offset: -5}, {Offset: 11}, {Offset: 11, HeadLength: 5000, HeadHash: "x"}, {Offset: 1 << 40, HeadLength: 5, HeadHash: "x"}} {
		if lines, result := readAll(t, path, broken); !result.WasReplaced || len(lines) != 3 {
			t.Errorf("%+v: got %q %+v", broken, lines, result)
		}
	}
}

func TestHugeLinesAreSkipped(t *testing.T) {
	t.Parallel()
	path := filepath.Join(t.TempDir(), "log")
	fits, tooLong := strings.Repeat("a", maxLineBytes-1), strings.Repeat("b", maxLineBytes)
	write(t, path, "before\n"+tooLong+"\n"+fits+"\nafter\n"+tooLong)
	lines, result := readAll(t, path, Position{})
	if len(lines) != 3 || lines[0] != "before" || len(lines[1]) != len(fits) || lines[2] != "after" || result.SkippedLines != 1 {
		t.Errorf("got %d lines %+v", len(lines), result)
	}
	if result.Position.Offset != int64(len("before\n")+len(tooLong)+1+len(fits)+1+len("after\n")) {
		t.Errorf("got %+v", result.Position)
	}
}

func TestReadingCanStopAndGoOn(t *testing.T) {
	t.Parallel()
	path := filepath.Join(t.TempDir(), "log")
	write(t, path, strings.Repeat("line\n", 10))
	position, total := Position{}, 0
	for rounds := 0; ; rounds++ {
		count := 0
		result, err := Read(t.Context(), ReadParams{Path: path, Position: position, Handle: func([]byte) bool { count++; return count < 3 }})
		if err != nil {
			t.Fatal(err)
		}
		position, total = result.Position, total+count
		if !result.HasMore {
			if total != 10 || rounds != 3 {
				t.Errorf("got %d lines in %d rounds", total, rounds)
			}
			break
		}
	}
	cancelled, cancel := context.WithCancel(t.Context())
	cancel()
	if result, err := Read(cancelled, ReadParams{Path: path, Handle: func([]byte) bool { t.Error("must not read"); return true }}); err != nil || !result.HasMore || result.Position != (Position{}) {
		t.Errorf("got %+v %v", result, err)
	}
}

func TestEnd(t *testing.T) {
	t.Parallel()
	path := filepath.Join(t.TempDir(), "log")
	if position, err := End(path); err != nil || position != (Position{}) {
		t.Errorf("a missing file starts at zero, got %+v %v", position, err)
	}
	for content, want := range map[string]int64{
		"":             0,
		"half":         0,
		"one\n":        4,
		"one\nhalf":    4,
		"one\ntwo\nha": 8,
		"one\n" + strings.Repeat("x", 3*readBufferLen): 4,
	} {
		write(t, path, content)
		if position, err := End(path); err != nil || position.Offset != want {
			t.Errorf("%.20q: got %+v %v", content, position, err)
		}
	}
	if _, err := End(filepath.Dir(path)); err == nil {
		t.Error("a folder is not a log")
	}
}
