package secrets

import (
	"errors"
	"fmt"

	"github.com/zalando/go-keyring"
)

type OSKeyring struct{}

func NewOSKeyring() OSKeyring {
	return OSKeyring{}
}

func (OSKeyring) Set(id, secret string) error {
	if err := keyring.Set(service, id, secret); err != nil {
		return fmt.Errorf("keychain set: %w", err)
	}
	return nil
}

func (OSKeyring) Get(id string) (string, error) {
	secret, err := keyring.Get(service, id)
	if errors.Is(err, keyring.ErrNotFound) {
		return "", ErrNotFound
	}
	if err != nil {
		return "", fmt.Errorf("keychain get: %w", err)
	}
	return secret, nil
}

func (OSKeyring) Delete(id string) error {
	err := keyring.Delete(service, id)
	if err != nil && !errors.Is(err, keyring.ErrNotFound) {
		return fmt.Errorf("keychain delete: %w", err)
	}
	return nil
}
