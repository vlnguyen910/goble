package secrets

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
