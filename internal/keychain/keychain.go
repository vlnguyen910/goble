package keychain

import (
	"errors"
	"fmt"
	"os"

	"github.com/zalando/go-keyring"
)

const (
	service       = "goble"
	MachineIDPath = "/etc/machine-id"
)

var ErrNotFound = errors.New("secret not found")

type SecretStore interface {
	Set(id, secret string) error
	Get(id string) (string, error)
	Delete(id string) error
}

var (
	_ SecretStore = (*Memory)(nil)
	_ SecretStore = System{}
)

type Memory struct {
	secrets map[string]string
}

func NewMemory() *Memory {
	return &Memory{secrets: map[string]string{}}
}

func (m *Memory) Set(id, secret string) error {
	m.secrets[id] = secret
	return nil
}

func (m *Memory) Get(id string) (string, error) {
	secret, ok := m.secrets[id]
	if !ok {
		return "", ErrNotFound
	}
	return secret, nil
}

func (m *Memory) Delete(id string) error {
	delete(m.secrets, id)
	return nil
}

func Detect(secretsPath, machineIDPath string) (SecretStore, error) {
	if _, err := os.Stat(secretsPath); err == nil {
		return NewFile(secretsPath, machineIDPath)
	}
	if _, err := keyring.Get(service, "probe"); errors.Is(err, keyring.ErrNotFound) {
		return System{}, nil
	}
	return NewFile(secretsPath, machineIDPath)
}

type System struct{}

func NewSystem() System {
	return System{}
}

func (System) Set(id, secret string) error {
	if err := keyring.Set(service, id, secret); err != nil {
		return fmt.Errorf("keychain set: %w", err)
	}
	return nil
}

func (System) Get(id string) (string, error) {
	secret, err := keyring.Get(service, id)
	if errors.Is(err, keyring.ErrNotFound) {
		return "", ErrNotFound
	}
	if err != nil {
		return "", fmt.Errorf("keychain get: %w", err)
	}
	return secret, nil
}

func (System) Delete(id string) error {
	err := keyring.Delete(service, id)
	if err != nil && !errors.Is(err, keyring.ErrNotFound) {
		return fmt.Errorf("keychain delete: %w", err)
	}
	return nil
}
