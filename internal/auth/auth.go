package auth

import (
	"errors"
)

var ErrUnauthorized = errors.New("unauthorized")

type Manager struct {
	apiKey string
}

func NewManager(apiKey string) *Manager {
	return &Manager{apiKey: apiKey}
}

func (m *Manager) Authenticate(key string) error {
	if key == "" || key != m.apiKey {
		return ErrUnauthorized
	}
	return nil
}
