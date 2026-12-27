package storage

import (
	"errors"
	"fmt"
	"slices"
	"sync"
	"time"
)

var ErrQueryNotFound = errors.New("saved query not found")

type SavedQuery struct {
	ID        string    `json:"id"`
	ConnID    string    `json:"conn_id"`
	Name      string    `json:"name"`
	SQL       string    `json:"sql"`
	UpdatedAt time.Time `json:"updated_at"`
}

type QueryStore struct {
	mu   sync.Mutex
	path string
}

func NewQueryStore(path string) *QueryStore {
	return &QueryStore{path: path}
}

func (s *QueryStore) List(connID string) ([]SavedQuery, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	all, err := readList[SavedQuery](s.path)
	if err != nil {
		return nil, err
	}
	out := slices.DeleteFunc(all, func(q SavedQuery) bool { return q.ConnID != connID })
	slices.SortStableFunc(out, func(a, b SavedQuery) int { return b.UpdatedAt.Compare(a.UpdatedAt) })
	return out, nil
}

func (s *QueryStore) Save(q SavedQuery) (SavedQuery, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	all, err := readList[SavedQuery](s.path)
	if err != nil {
		return SavedQuery{}, err
	}
	q.UpdatedAt = time.Now()
	if q.ID == "" {
		if q.ID, err = newID(); err != nil {
			return SavedQuery{}, err
		}
		all = append(all, q)
	} else {
		i := slices.IndexFunc(all, func(o SavedQuery) bool { return o.ID == q.ID && o.ConnID == q.ConnID })
		if i < 0 {
			return SavedQuery{}, fmt.Errorf("%w: %s", ErrQueryNotFound, q.ID)
		}
		all[i] = q
	}
	return q, writeList(s.path, all)
}

func (s *QueryStore) Delete(id string) error {
	return s.remove(func(q SavedQuery) bool { return q.ID == id })
}

func (s *QueryStore) DeleteForConn(connID string) error {
	return s.remove(func(q SavedQuery) bool { return q.ConnID == connID })
}

func (s *QueryStore) remove(match func(SavedQuery) bool) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	all, err := readList[SavedQuery](s.path)
	if err != nil {
		return err
	}
	kept := slices.DeleteFunc(slices.Clone(all), match)
	if len(kept) == len(all) {
		return nil
	}
	return writeList(s.path, kept)
}
