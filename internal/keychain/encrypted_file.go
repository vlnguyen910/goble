package keychain

import (
	"bytes"
	"crypto/aes"
	"crypto/cipher"
	"crypto/hkdf"
	"crypto/rand"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sync"
)

const (
	fileVersion = 1
	saltSize    = 16
	keyInfo     = "goble secrets v1"
)

var ErrUnreadable = errors.New("saved passwords cannot be decrypted on this machine")

var _ Store = (*EncryptedFile)(nil)

type EncryptedFile struct {
	path string
	salt []byte
	key  []byte
	mu   sync.Mutex
}

type fileData struct {
	V     int    `json:"v"`
	Salt  []byte `json:"salt"`
	Nonce []byte `json:"nonce"`
	Data  []byte `json:"data"`
}

func NewEncryptedFile(path, machineIDPath string) (*EncryptedFile, error) {
	raw, err := os.ReadFile(machineIDPath)
	if err != nil {
		return nil, fmt.Errorf("encrypted file: read machine id: %w", err)
	}
	machineID := bytes.TrimSpace(raw)
	if len(machineID) == 0 {
		return nil, fmt.Errorf("encrypted file: machine id %s is empty", machineIDPath)
	}

	fd, err := readFileData(path)
	if err != nil && !errors.Is(err, ErrUnreadable) {
		return nil, err
	}
	salt := fd.Salt
	if len(salt) != saltSize {
		salt = make([]byte, saltSize)
		rand.Read(salt)
	}

	key, err := hkdf.Key(sha256.New, machineID, salt, keyInfo, 32)
	if err != nil {
		return nil, fmt.Errorf("encrypted file: derive key: %w", err)
	}
	return &EncryptedFile{path: path, salt: salt, key: key}, nil
}

func (f *EncryptedFile) Get(id string) (string, error) {
	f.mu.Lock()
	defer f.mu.Unlock()

	secrets, err := f.load()
	if err != nil {
		return "", err
	}
	secret, ok := secrets[id]
	if !ok {
		return "", ErrNotFound
	}
	return secret, nil
}

func (f *EncryptedFile) Set(id, secret string) error {
	f.mu.Lock()
	defer f.mu.Unlock()

	secrets, err := f.loadForWrite()
	if err != nil {
		return err
	}
	secrets[id] = secret
	return f.save(secrets)
}

func (f *EncryptedFile) Delete(id string) error {
	f.mu.Lock()
	defer f.mu.Unlock()

	secrets, err := f.loadForWrite()
	if err != nil {
		return err
	}
	if _, ok := secrets[id]; !ok {
		return nil
	}
	delete(secrets, id)
	return f.save(secrets)
}

func (f *EncryptedFile) loadForWrite() (map[string]string, error) {
	secrets, err := f.load()
	if errors.Is(err, ErrUnreadable) {
		return map[string]string{}, nil
	}
	return secrets, err
}

func (f *EncryptedFile) load() (map[string]string, error) {
	fd, err := readFileData(f.path)
	if err != nil {
		return nil, err
	}
	if fd.Data == nil {
		return map[string]string{}, nil
	}

	gcm, err := f.gcm()
	if err != nil {
		return nil, err
	}
	if fd.V != fileVersion || !bytes.Equal(fd.Salt, f.salt) || len(fd.Nonce) != gcm.NonceSize() {
		return nil, ErrUnreadable
	}
	plain, err := gcm.Open(nil, fd.Nonce, fd.Data, nil)
	if err != nil {
		return nil, ErrUnreadable
	}

	secrets := map[string]string{}
	if err := json.Unmarshal(plain, &secrets); err != nil {
		return nil, ErrUnreadable
	}
	return secrets, nil
}

func (f *EncryptedFile) save(secrets map[string]string) error {
	plain, err := json.Marshal(secrets)
	if err != nil {
		return fmt.Errorf("encrypted file: encode: %w", err)
	}
	gcm, err := f.gcm()
	if err != nil {
		return err
	}
	nonce := make([]byte, gcm.NonceSize())
	rand.Read(nonce)

	data, err := json.Marshal(fileData{
		V:     fileVersion,
		Salt:  f.salt,
		Nonce: nonce,
		Data:  gcm.Seal(nil, nonce, plain, nil),
	})
	if err != nil {
		return fmt.Errorf("encrypted file: encode: %w", err)
	}
	return writeAtomic(f.path, data)
}

func (f *EncryptedFile) gcm() (cipher.AEAD, error) {
	block, err := aes.NewCipher(f.key)
	if err != nil {
		return nil, fmt.Errorf("encrypted file: %w", err)
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, fmt.Errorf("encrypted file: %w", err)
	}
	return gcm, nil
}

func readFileData(path string) (fileData, error) {
	raw, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) || (err == nil && len(raw) == 0) {
		return fileData{}, nil
	}
	if err != nil {
		return fileData{}, fmt.Errorf("encrypted file: read %s: %w", path, err)
	}
	var fd fileData
	if err := json.Unmarshal(raw, &fd); err != nil {
		return fileData{}, ErrUnreadable
	}
	return fd, nil
}

func writeAtomic(path string, data []byte) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return fmt.Errorf("encrypted file: create %s: %w", dir, err)
	}
	tmp, err := os.CreateTemp(dir, "secrets-*.tmp")
	if err != nil {
		return fmt.Errorf("encrypted file: create temp file: %w", err)
	}
	defer os.Remove(tmp.Name())

	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		return fmt.Errorf("encrypted file: write temp file: %w", err)
	}
	if err := tmp.Sync(); err != nil {
		tmp.Close()
		return fmt.Errorf("encrypted file: sync temp file: %w", err)
	}
	if err := tmp.Close(); err != nil {
		return fmt.Errorf("encrypted file: close temp file: %w", err)
	}
	if err := os.Rename(tmp.Name(), path); err != nil {
		return fmt.Errorf("encrypted file: replace %s: %w", path, err)
	}
	return nil
}
