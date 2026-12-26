package ignore

import (
	"os"
	"path/filepath"
	"testing"
)

func load(t *testing.T, content string) (List, string, error) {
	t.Helper()
	home, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(home, "ignore.json")
	if content != "" {
		if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	list, err := Load(path, home)
	return list, home, err
}

func TestNoList(t *testing.T) {
	t.Parallel()
	list, home, err := load(t, "")
	if err != nil || list.HasDirectory(home) || list.HasRemote([]string{"github.com/a/b"}) || list.IsMentionedIn(home) {
		t.Fatalf("got %+v %v", list, err)
	}
}

func TestDirectories(t *testing.T) {
	t.Parallel()
	list, home, err := load(t, `{"directories": ["~/work", "~/my files/"]}`)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(home, "work", "app"), 0o700); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(home, "link")
	if err := os.Symlink(filepath.Join(home, "work", "app"), link); err != nil {
		t.Skip("needs links")
	}
	for directory, want := range map[string]bool{
		filepath.Join(home, "work"):             true,
		filepath.Join(home, "work", "app", "x"): true,
		filepath.Join(home, "my files", "a"):    true,
		filepath.Join(home, "x", "..", "work"):  true,
		link:                                    true,
		filepath.Join(home, "workshop"):         false,
		filepath.Join(home, "other", "work"):    false,
		home:                                    false,
		"":                                      false,
	} {
		if got := list.HasDirectory(directory); got != want {
			t.Errorf("%q: got %t", directory, got)
		}
	}
	for text, want := range map[string]bool{
		`{"command":"cat ` + filepath.ToSlash(home) + `/work/a.go"}`: true,
		`{"command":"cd ~/work && ls"}`:                              true,
		`{"command":"ls \"$HOME/work\""}`:                            true,
		`{"command":"ls ${HOME}/my files/x"}`:                        true,
		`{"command":"ls ~/workshop ~/work.old ~/work-2"}`:            false,
		`{"command":"ls ~/workshop ~/work"}`:                         true,
		`{"command":"make work"}`:                                    false,
		``:                                                           false,
	} {
		if got := list.IsMentionedIn(text); got != want {
			t.Errorf("%s: got %t", text, got)
		}
	}
}

func TestRemotes(t *testing.T) {
	t.Parallel()
	list, _, err := load(t, `{"git_remote_urls": ["github.com/Company", "git@gitlab.com:group/app.git", "https://git.example.com"]}`)
	if err != nil {
		t.Fatal(err)
	}
	for remote, want := range map[string]bool{
		"git@github.com:company/app.git":            true,
		"https://user:token@github.com/Company/app": true,
		"ssh://git@github.com:22/company/app":       true,
		"https://github.com/company2/app":           false,
		"https://github.com/me/company":             false,
		"https://gitlab.com/group/app":              true,
		"https://gitlab.com/group/app2":             false,
		"https://git.example.com/any/thing":         true,
		"/local/repository":                         false,
		"":                                          false,
	} {
		if got := list.HasRemote([]string{"https://example.com/x", remote}); got != want {
			t.Errorf("%q: got %t", remote, got)
		}
	}
}

func TestInvalidLists(t *testing.T) {
	t.Parallel()
	for _, content := range []string{`{`, `[]`, `{"directories": ["work"]}`, `{"directories": [""]}`, `{"directories": "~/work"}`, `{"git_remote_urls": [" "]}`} {
		if _, _, err := load(t, content); err == nil {
			t.Errorf("%s: want an error", content)
		}
	}
}
