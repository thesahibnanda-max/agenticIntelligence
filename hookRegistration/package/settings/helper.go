package settings

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"time"

	"github.com/thesahibnanda-max/agenticIntelligence/hookRegistration/package/utils"
)

const maxAttempts = 5

func (s *settings) update(edit func(data []byte) ([]byte, error)) (Result, error) {
	path := s.params.Path
	if target, err := filepath.EvalSymlinks(path); err == nil {
		path = target
	} else if !errors.Is(err, os.ErrNotExist) {
		return Result{}, fmt.Errorf("find settings file: %w", err)
	}

	for range maxAttempts {
		original, mode, err := s.read(path)
		if err != nil {
			return Result{}, err
		}
		data := original
		if len(bytes.TrimSpace(data)) == 0 {
			data = []byte("{}\n")
		}
		edited, err := edit(data)
		if err != nil {
			return Result{}, fmt.Errorf("nothing was changed in %s: %w", path, err)
		}
		result := Result{Warnings: s.warnings(edited)}
		if bytes.Equal(edited, data) {
			return result, nil
		}
		if mode&0o200 == 0 {
			return Result{}, fmt.Errorf("nothing was changed: %s is read-only", path)
		}
		if err := s.checkOnlyOursChanged(data, edited); err != nil {
			return Result{}, fmt.Errorf("nothing was changed in %s: %w", path, err)
		}
		result.HasChanged = true
		result.BackupPath, err = s.backup(original)
		if err != nil {
			return Result{}, err
		}
		isWritten, err := s.write(path, original, edited, mode)
		if err != nil {
			return Result{}, err
		}
		if isWritten {
			return result, nil
		}
	}
	return Result{}, fmt.Errorf("nothing was changed in %s: another program keeps changing it", path)
}

func (s *settings) read(path string) ([]byte, os.FileMode, error) {
	info, err := os.Stat(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil, 0o600, nil
	}
	if err != nil {
		return nil, 0, fmt.Errorf("read settings file: %w", err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, 0, fmt.Errorf("read settings file: %w", err)
	}
	return data, info.Mode().Perm(), nil
}

func (s *settings) backup(data []byte) (string, error) {
	if len(data) == 0 {
		return "", nil
	}
	if err := os.MkdirAll(s.params.BackupDirectory, 0o700); err != nil {
		return "", fmt.Errorf("create backup folder: %w", err)
	}
	path := filepath.Join(s.params.BackupDirectory, "settings-"+time.Now().UTC().Format("20060102-150405.000000000")+".json")
	if err := os.WriteFile(path, data, 0o600); err != nil {
		return "", fmt.Errorf("back up settings file: %w", err)
	}
	return path, nil
}

func (s *settings) write(path string, original []byte, edited []byte, mode os.FileMode) (isWritten bool, err error) {
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return false, fmt.Errorf("create settings folder: %w", err)
	}
	temporary, err := os.CreateTemp(filepath.Dir(path), ".settings.*.tmp")
	if err != nil {
		return false, fmt.Errorf("create temporary settings file: %w", err)
	}
	defer os.Remove(temporary.Name())
	_, writeErr := temporary.Write(edited)
	if err := errors.Join(writeErr, temporary.Sync(), temporary.Close(), os.Chmod(temporary.Name(), mode)); err != nil {
		return false, fmt.Errorf("write temporary settings file: %w", err)
	}

	current, _, err := s.read(path)
	if err != nil {
		return false, err
	}
	if !bytes.Equal(current, original) {
		return false, nil
	}
	if err := os.Rename(temporary.Name(), path); err != nil {
		return false, fmt.Errorf("save settings file: %w", err)
	}
	return true, nil
}

func (s *settings) isOurs(command string) bool {
	name := command[strings.LastIndexAny(command, `/\`)+1:]
	return strings.TrimSuffix(name, ".exe") == s.params.Program
}

func (s *settings) isRegistered(root *node) bool {
	expected := map[string]int{}
	for _, hook := range s.params.Hooks {
		encoded, _ := utils.FromObjectToStringOrByteArray[Hook, string](hook)
		expected[hook.Event+encoded]++
	}
	if hooks := root.child("hooks"); hooks != nil {
		for _, event := range hooks.children {
			for _, group := range event.children {
				handlers := group.child("hooks")
				if handlers == nil {
					continue
				}
				for _, handler := range handlers.children {
					command := handler.child("command")
					if command == nil {
						continue
					}
					text, _ := command.value.(string)
					if !s.isOurs(text) {
						continue
					}
					if len(group.children) != 1 || len(handlers.children) != 1 || len(handler.children) != 4 {
						return false
					}
					encoded, _ := utils.FromObjectToStringOrByteArray[Hook, string](s.hookOf(handler))
					expected[event.key+encoded]--
				}
			}
		}
	}
	for _, count := range expected {
		if count != 0 {
			return false
		}
	}
	return true
}

func (s *settings) hookOf(handler *node) Hook {
	hook := Hook{Args: []string{}}
	for _, field := range handler.children {
		text, _ := field.value.(string)
		switch field.key {
		case "type":
			hook.Type = text
		case "command":
			hook.Command = text
		case "timeout":
			_, _ = fmt.Sscan(fmt.Sprint(field.value), &hook.Timeout)
		case "args":
			for _, argument := range field.children {
				value, _ := argument.value.(string)
				hook.Args = append(hook.Args, value)
			}
		}
	}
	return hook
}

func (s *settings) removeOurs(data []byte) ([]byte, error) {
	for {
		root, err := s.parse(data)
		if err != nil {
			return nil, err
		}
		edited := s.removeOne(data, root)
		if edited == nil {
			return data, nil
		}
		data = edited
	}
}

func (s *settings) removeOne(data []byte, root *node) []byte {
	if hooks := root.child("hooks"); hooks != nil {
		for i, event := range hooks.children {
			for j, group := range event.children {
				handlers := group.child("hooks")
				if handlers == nil {
					continue
				}
				for k, handler := range handlers.children {
					command := handler.child("command")
					if command == nil {
						continue
					}
					if text, _ := command.value.(string); !s.isOurs(text) {
						continue
					}
					if len(handlers.children) > 1 {
						return s.remove(data, handlers, k)
					}
					return s.removeUpwards(data, []*node{root, hooks, event}, []int{slices.Index(root.children, hooks), i, j})
				}
			}
		}
	}
	return nil
}

func (s *settings) removeUpwards(data []byte, containers []*node, indexes []int) []byte {
	level := len(containers) - 1
	for level > 0 && len(containers[level].children) == 1 {
		level--
	}
	return s.remove(data, containers[level], indexes[level])
}

func (s *settings) checkOnlyOursChanged(original []byte, edited []byte) error {
	before, err := utils.FromStringOrByteArrayToObject[map[string]any](original)
	if err != nil {
		return fmt.Errorf("read the original settings: %w", err)
	}
	after, err := utils.FromStringOrByteArrayToObject[map[string]any](edited)
	if err != nil {
		return fmt.Errorf("the new settings would be broken: %w", err)
	}
	if !reflect.DeepEqual(s.withoutOurs(before), s.withoutOurs(after)) {
		return fmt.Errorf("the change would have touched other settings")
	}
	return nil
}

func (s *settings) withoutOurs(root map[string]any) map[string]any {
	if hooks, ok := root["hooks"].(map[string]any); ok {
		for event, value := range hooks {
			groups, ok := value.([]any)
			if !ok {
				continue
			}
			kept := []any{}
			for _, value := range groups {
				group, _ := value.(map[string]any)
				handlers, ok := group["hooks"].([]any)
				if !ok {
					kept = append(kept, value)
					continue
				}
				others := slices.DeleteFunc(slices.Clone(handlers), func(value any) bool {
					handler, _ := value.(map[string]any)
					command, _ := handler["command"].(string)
					return s.isOurs(command)
				})
				if len(others) == 0 && len(handlers) > 0 {
					continue
				}
				group["hooks"] = others
				kept = append(kept, group)
			}
			hooks[event] = kept
			if len(kept) == 0 {
				delete(hooks, event)
			}
		}
		if len(hooks) == 0 {
			delete(root, "hooks")
		}
	}
	return root
}

func (s *settings) warnings(data []byte) []string {
	content, err := utils.FromStringOrByteArrayToObject[struct {
		DisableAllHooks bool `json:"disableAllHooks"`
		Permissions     struct {
			Deny []string `json:"deny"`
			Ask  []string `json:"ask"`
		} `json:"permissions"`
	}](data)
	if err != nil {
		return nil
	}
	warnings := []string{}
	if content.DisableAllHooks {
		warnings = append(warnings, "disableAllHooks is on in your settings, so no hook will run until you turn it off")
	}
	for _, rule := range append(content.Permissions.Deny, content.Permissions.Ask...) {
		isBare := slices.Contains([]string{"Read", "Edit", "Write", "Bash"}, rule)
		if isBare || strings.Contains(rule, "agenticIntelligence") || strings.Contains(rule, "curl") {
			warnings = append(warnings, fmt.Sprintf("your permission rule %q may stop the agent from saving its project or scores", rule))
		}
	}
	return warnings
}
