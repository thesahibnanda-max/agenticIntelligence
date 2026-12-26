package settings

import (
	"bytes"
	"encoding/json"
	"fmt"
	"math/rand/v2"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
)

const program = "our-hook"

func newSettings(t *testing.T, content string, events ...string) (*settings, string) {
	t.Helper()
	directory := t.TempDir()
	path := filepath.Join(directory, "config", "settings.json")
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o640); err != nil {
		t.Fatal(err)
	}
	return &settings{params: newParams(path, directory, events...)}, path
}

func newParams(path string, directory string, events ...string) Params {
	if len(events) == 0 {
		events = []string{"SessionStart", "PreToolUse", "SessionEnd"}
	}
	hooks := []Hook{}
	for i, event := range events {
		hooks = append(hooks, Hook{Event: event, Type: "command", Command: "/home/a b/bin/" + program, Args: []string{"hook", "x"}, Timeout: uint(5 + i)})
	}
	return Params{Path: path, BackupDirectory: filepath.Join(directory, "backups"), Program: program, Hooks: hooks}
}

func content(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func countOurs(t *testing.T, data string) map[string]int {
	t.Helper()
	var root struct {
		Hooks map[string][]struct {
			Hooks []struct {
				Type, Command string
				Args          []string
				Timeout       int
			}
		}
	}
	if err := json.Unmarshal([]byte(data), &root); err != nil {
		t.Fatalf("%v in\n%s", err, data)
	}
	count := map[string]int{}
	for event, groups := range root.Hooks {
		for _, group := range groups {
			for _, handler := range group.Hooks {
				if strings.Contains(handler.Command, program) {
					count[event]++
					if handler.Type != "command" || !slices.Equal(handler.Args, []string{"hook", "x"}) || handler.Timeout == 0 {
						t.Errorf("incomplete hook %+v", handler)
					}
				}
			}
		}
	}
	return count
}

const pretty = `{
  "model": "opus",
  "env": { "A": "1",   "B": "\u00e9 <&> \/ नमस्ते 🎯" },
  "big": 12345678901234567890.12300,
  "permissions": {
    "allow": ["Bash(npm run *)", "Read"],
    "deny": []
  },
  "hooks": {
    "SessionStart": [
      {
        "hooks": [
          { "type": "command", "command": "/opt/other/tool -agent x", "timeout": 10 }
        ]
      }
    ],
    "PreToolUse": [
      {
        "matcher": "Bash",
        "hooks": [
          {
            "type": "command",
            "command": "check.sh"
          },
          {"type": "http", "url": "http://localhost/our-hook"}
        ]
      }
    ],
    "Stop": []
  },
  "last": true
}
`

func TestNothingElseChanges(t *testing.T) {
	t.Parallel()
	for name, original := range map[string]string{
		"pretty":              pretty,
		"no last line break":  strings.TrimSpace(pretty),
		"four spaces":         strings.ReplaceAll(pretty, "  ", "    "),
		"tabs":                strings.ReplaceAll(pretty, "  ", "\t"),
		"windows line breaks": strings.ReplaceAll(pretty, "\n", "\r\n"),
		"one line":            `{"model":"opus","hooks":{"PreToolUse":[{"matcher":"Bash","hooks":[{"type":"command","command":"x"}]}]}}`,
		"one line, spaces":    `{ "a": [1, 2],  "hooks": { "SessionEnd": [ { "hooks": [ {"type": "command", "command": "x"} ] } ] } }`,
		"no hooks yet":        "{\n  \"model\": \"opus\"\n}\n",
		"other events only":   "{\n  \"hooks\": {\n    \"Stop\": [\n      {\"hooks\": []}\n    ]\n  }\n}",
		"empty object":        "{}\n",
		"strange spacing":     "\n\n {\"a\" :1 ,\n\n\"hooks\" : {\"SessionStart\":[ {\"hooks\":[{\"command\":\"x\"}]} ]} , \"b\":\n[] }\n\n",
	} {
		s, path := newSettings(t, original)
		first, err := s.Register()
		if err != nil || !first.HasChanged {
			t.Fatalf("%s: got %+v %v", name, first, err)
		}
		registered := content(t, path)
		if count := countOurs(t, registered); len(count) != 3 || count["SessionStart"]+count["PreToolUse"]+count["SessionEnd"] != 3 {
			t.Errorf("%s: got %v in\n%s", name, count, registered)
		}
		if content(t, first.BackupPath) != original {
			t.Errorf("%s: the backup is not the original", name)
		}
		rest := []byte(registered)
		for _, character := range []byte(original) {
			index := bytes.IndexByte(rest, character)
			if index < 0 {
				t.Fatalf("%s: something was removed:\n%s", name, registered)
			}
			rest = rest[index+1:]
		}

		second, err := s.Register()
		if err != nil || second.HasChanged || second.BackupPath != "" || content(t, path) != registered {
			t.Errorf("%s: registering again changed something: %+v %v", name, second, err)
		}
		removed, err := s.Unregister()
		if err != nil || !removed.HasChanged || content(t, path) != original {
			t.Errorf("%s: removing did not give back the original: %v\n%s", name, err, content(t, path))
		}
		again, err := s.Unregister()
		if err != nil || again.HasChanged {
			t.Errorf("%s: removing again changed something: %v", name, err)
		}
		if info, _ := os.Stat(path); runtime.GOOS != "windows" && info.Mode().Perm() != 0o640 {
			t.Errorf("%s: the file mode changed to %v", name, info.Mode())
		}
		files, _ := os.ReadDir(filepath.Dir(path))
		if len(files) != 1 {
			t.Errorf("%s: files were left behind: %v", name, files)
		}
	}
}

func TestLooksLikeTheRestOfTheFile(t *testing.T) {
	t.Parallel()
	s, path := newSettings(t, "{\n    \"model\": \"opus\"\n}\n", "Stop")
	if _, err := s.Register(); err != nil {
		t.Fatal(err)
	}
	want := `{
    "model": "opus",
    "hooks": {
        "Stop": [
            {
                "hooks": [
                    {
                        "type": "command",
                        "command": "/home/a b/bin/our-hook",
                        "args": [
                            "hook",
                            "x"
                        ],
                        "timeout": 5
                    }
                ]
            }
        ]
    }
}
`
	if got := content(t, path); got != want {
		t.Errorf("got\n%s", got)
	}
}

func TestMissingAndEmptyFiles(t *testing.T) {
	t.Parallel()
	directory := t.TempDir()
	missing := &settings{params: newParams(filepath.Join(directory, "new", "settings.json"), directory)}
	empty, _ := newSettings(t, " \n")
	for name, s := range map[string]*settings{"missing": missing, "empty": empty} {
		if result, err := s.Register(); err != nil || !result.HasChanged || len(countOurs(t, content(t, s.params.Path))) != 3 {
			t.Fatalf("%s: got %+v %v", name, result, err)
		}
		if _, err := s.Unregister(); err != nil || content(t, s.params.Path) != "{}\n" {
			t.Errorf("%s: got %q %v", name, content(t, s.params.Path), err)
		}
	}
	untouched := &settings{params: newParams(filepath.Join(directory, "never", "settings.json"), directory)}
	if result, err := untouched.Unregister(); err != nil || result.HasChanged {
		t.Errorf("got %+v %v", result, err)
	}
	if _, err := os.Stat(untouched.params.Path); err == nil {
		t.Error("removing created a settings file")
	}
}

func TestUnexpectedFilesAreLeftAlone(t *testing.T) {
	t.Parallel()
	for name, original := range map[string]string{
		"trailing comma":  `{"a": 1,}`,
		"comment":         "{\n  // hi\n  \"a\": 1\n}",
		"cut off":         `{"a": {"b": 1`,
		"text after":      `{"a": 1} x`,
		"byte order mark": "\uFEFF{}",
		"list":            `[]`,
		"hooks twice":     `{"hooks": {}, "hooks": {"Stop": []}}`,
		"event twice":     `{"hooks": {"Stop": [], "Stop": []}}`,
		"hooks is a list": `{"hooks": []}`,
		"hooks is null":   `{"hooks": null}`,
		"event is object": `{"hooks": {"SessionStart": {}}}`,
	} {
		s, path := newSettings(t, original)
		if result, err := s.Register(); err == nil || result.HasChanged {
			t.Errorf("%s: want an error", name)
		} else if !strings.Contains(err.Error(), "nothing was changed") {
			t.Errorf("%s: got %v", name, err)
		}
		if got := content(t, path); got != original {
			t.Errorf("%s: the file was changed to %q", name, got)
		}
		if _, err := os.Stat(s.params.BackupDirectory); err == nil {
			t.Errorf("%s: a backup was made for nothing", name)
		}
	}
}

func TestOnlyOurOldEntriesAreReplaced(t *testing.T) {
	t.Parallel()
	original := `{
  "hooks": {
    "SessionStart": [
      {"hooks": [{"type": "command", "command": "first"}, {"type": "command", "command": "C:\\old\\our-hook.exe", "args": ["hook"]}, {"type": "command", "command": "last"}]},
      {"hooks": [{"type": "command", "command": "/old/our-hook"}]},
      {"matcher": "x", "hooks": [{"type": "command", "command": "our-hook-of-someone-else"}]}
    ],
    "Notification": [{"hooks": [{"type": "command", "command": "/old/our-hook"}]}]
  }
}`
	s, path := newSettings(t, original)
	if _, err := s.Register(); err != nil {
		t.Fatal(err)
	}
	registered := content(t, path)
	for _, want := range []string{`"first"`, `"last"`, `"our-hook-of-someone-else"`} {
		if strings.Count(registered, want) != 1 {
			t.Errorf("%s is gone from\n%s", want, registered)
		}
	}
	if strings.Contains(registered, "old") || strings.Contains(registered, "Notification") {
		t.Errorf("old entries are left in\n%s", registered)
	}
	if _, err := s.Unregister(); err != nil {
		t.Fatal(err)
	}
	want := `{
  "hooks": {
    "SessionStart": [
      {"hooks": [{"type": "command", "command": "first"}, {"type": "command", "command": "last"}]},
      {"matcher": "x", "hooks": [{"type": "command", "command": "our-hook-of-someone-else"}]}
    ]
  }
}`
	if got := content(t, path); got != want {
		t.Errorf("got\n%s", got)
	}
}

func TestLinksAndReadOnlyFiles(t *testing.T) {
	t.Parallel()
	if runtime.GOOS == "windows" {
		t.Skip("needs links and file modes")
	}
	s, path := newSettings(t, pretty)
	link := filepath.Join(t.TempDir(), "settings.json")
	if err := os.Symlink(path, link); err != nil {
		t.Fatal(err)
	}
	s.params.Path = link
	if _, err := s.Register(); err != nil {
		t.Fatal(err)
	}
	if info, err := os.Lstat(link); err != nil || info.Mode()&os.ModeSymlink == 0 || len(countOurs(t, content(t, path))) != 3 {
		t.Errorf("the link was replaced: %v %v", info, err)
	}

	locked, path := newSettings(t, pretty)
	if err := os.Chmod(path, 0o440); err != nil {
		t.Fatal(err)
	}
	if _, err := locked.Register(); err == nil || content(t, path) != pretty {
		t.Errorf("a read-only file should be left alone, got %v", err)
	}
}

func TestChangesByOthersAreKept(t *testing.T) {
	t.Parallel()
	s, path := newSettings(t, "{}")
	if isWritten, err := s.write(path, []byte(`{"older": 1}`), []byte(`{"ours": 1}`), 0o600); err != nil || isWritten || content(t, path) != "{}" {
		t.Fatalf("got %t %v", isWritten, err)
	}
	attempts := 0
	_, err := s.update(func(data []byte) ([]byte, error) {
		attempts++
		if attempts == 1 {
			if err := os.WriteFile(path, []byte(`{"theirs": 1}`), 0o600); err != nil {
				t.Fatal(err)
			}
		}
		return s.appendTo(data, hookGroup{Hooks: s.params.Hooks[:1]}, "hooks", "Stop")
	})
	if err != nil || attempts != 2 || !strings.Contains(content(t, path), `"theirs"`) || countOurs(t, content(t, path))["Stop"] != 1 {
		t.Fatalf("after %d attempts: %v\n%s", attempts, err, content(t, path))
	}
	if err := s.checkOnlyOursChanged([]byte(`{"a": 1}`), []byte(`{"a": 2}`)); err == nil {
		t.Error("a change to other settings must be refused")
	}
}

func TestWarnings(t *testing.T) {
	t.Parallel()
	s, _ := newSettings(t, `{"disableAllHooks": true, "permissions": {"deny": ["Write", "Bash(rm *)"], "ask": ["Edit(~/agenticIntelligence/**)"]}}`)
	result, err := s.Register()
	if err != nil || len(result.Warnings) != 3 {
		t.Fatalf("got %q %v", result.Warnings, err)
	}
	if quiet, err := s.Register(); err != nil || quiet.HasChanged || len(quiet.Warnings) != 3 {
		t.Fatalf("got %+v %v", quiet, err)
	}
}

func randomJSON(depth int, space func() string) string {
	switch kind := rand.IntN(6); {
	case kind < 2 && depth > 0:
		items := []string{}
		for i := range rand.IntN(4) {
			items = append(items, fmt.Sprintf("%s\"k%d\"%s:%s%s%s", space(), i, space(), space(), randomJSON(depth-1, space), space()))
		}
		return "{" + strings.Join(items, ",") + "}"
	case kind < 4 && depth > 0:
		items := []string{}
		for range rand.IntN(4) {
			items = append(items, space()+randomJSON(depth-1, space)+space())
		}
		return "[" + strings.Join(items, ",") + "]"
	}
	return []string{`"a, b: {}[]\" \\ "`, "1.50e3", "true", "null", `""`, `"our-hook"`}[rand.IntN(6)]
}

func TestRandomFiles(t *testing.T) {
	t.Parallel()
	for range 400 {
		spaces := [][]string{{""}, {" "}, {"\n  ", "", "\t"}, {"\r\n    "}}[rand.IntN(4)]
		space := func() string { return spaces[rand.IntN(len(spaces))] }
		members := []string{}
		for i := range rand.IntN(4) {
			members = append(members, fmt.Sprintf("%s\"m%d\":%s%s", space(), i, space(), randomJSON(3, space)))
		}
		if rand.IntN(2) == 0 {
			groups := []string{}
			for range 1 + rand.IntN(3) {
				groups = append(groups, space()+`{"hooks":`+space()+`[{"command":`+space()+`"x"}]`+space()+`}`)
			}
			members = append(members, space()+`"hooks":`+space()+`{`+space()+`"PreToolUse":[`+strings.Join(groups, ",")+space()+`]`+space()+`}`)
		}
		rand.Shuffle(len(members), func(i, j int) { members[i], members[j] = members[j], members[i] })
		original := "{" + strings.Join(members, ",") + "}"

		s, _ := newSettings(t, "")
		root, err := s.parse([]byte(original))
		if err != nil {
			t.Fatalf("%v in %q", err, original)
		}
		if s.isRegistered(root) {
			t.Fatalf("not registered yet: %q", original)
		}
		data := []byte(original)
		for _, hook := range s.params.Hooks {
			if data, err = s.appendTo(data, hookGroup{Hooks: []Hook{hook}}, "hooks", hook.Event); err != nil {
				t.Fatalf("%v in %q", err, original)
			}
		}
		if err := s.checkOnlyOursChanged([]byte(original), data); err != nil {
			t.Fatalf("%v:\n%q\n%q", err, original, data)
		}
		if len(countOurs(t, string(data))) != 3 {
			t.Fatalf("hooks are missing in %q", data)
		}
		if root, err = s.parse(data); err != nil || !s.isRegistered(root) {
			t.Fatalf("it does not find its own hooks in %q: %v", data, err)
		}
		if data, err = s.removeOurs(data); err != nil || string(data) != original {
			t.Fatalf("removing did not give back the original: %v\n%q\n%q", err, original, data)
		}
	}
}
