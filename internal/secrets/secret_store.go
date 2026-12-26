package secrets

import (
	"errors"
	"os"

	"github.com/zalando/go-keyring"
)

const (
	service       = "goble"
	MachineIDPath = "/etc/machine-id"
)

var ErrNotFound = errors.New("secret not found")

type Store interface {
	Set(id, secret string) error
	Get(id string) (string, error)
	Delete(id string) error
}

var (
	_ Store = (*Memory)(nil)
	_ Store = OSKeyring{}
)

func Detect(secretsPath, machineIDPath string) (Store, error) {
	if _, err := os.Stat(secretsPath); err == nil {
		return NewEncryptedFile(secretsPath, machineIDPath)
	}
	if _, err := keyring.Get(service, "probe"); errors.Is(err, keyring.ErrNotFound) {
		return OSKeyring{}, nil
	}
	return NewEncryptedFile(secretsPath, machineIDPath)
}
