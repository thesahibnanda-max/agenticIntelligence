package settings

import (
	"bytes"
	"fmt"
)

type Settings interface {
	IsRegistered() (isRegistered bool, warnings []string, err error)
	Register() (Result, error)
	Unregister() (Result, error)
}

type settings struct {
	params Params
}

func NewSettings(params Params) Settings {
	return &settings{params: params}
}

func (s *settings) IsRegistered() (isRegistered bool, warnings []string, err error) {
	data, _, err := s.read(s.params.Path)
	if err != nil {
		return false, nil, err
	}
	if len(bytes.TrimSpace(data)) == 0 {
		return false, nil, nil
	}
	root, err := s.parse(data)
	if err != nil {
		return false, nil, fmt.Errorf("nothing was changed in %s: %w", s.params.Path, err)
	}
	return s.isRegistered(root), s.warnings(data), nil
}

func (s *settings) Register() (Result, error) {
	return s.update(func(data []byte) ([]byte, error) {
		root, err := s.parse(data)
		if err != nil {
			return nil, err
		}
		if s.isRegistered(root) {
			return data, nil
		}
		data, err = s.removeOurs(data)
		if err != nil {
			return nil, err
		}
		for _, hook := range s.params.Hooks {
			data, err = s.appendTo(data, hookGroup{Hooks: []Hook{hook}}, "hooks", hook.Event)
			if err != nil {
				return nil, fmt.Errorf("add %s hook: %w", hook.Event, err)
			}
		}
		return data, nil
	})
}

func (s *settings) Unregister() (Result, error) {
	return s.update(s.removeOurs)
}
