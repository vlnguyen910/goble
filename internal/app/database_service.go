package app

import (
	"context"

	"github.com/vlnguyen910/goble/internal/db"
)

const defaultLimit = 100

type Result struct {
	Columns   []db.Column `json:"columns"`
	Rows      [][]any     `json:"rows"`
	Truncated bool        `json:"truncated"`
}

type DatabaseService struct {
	sessions *Sessions
}

func NewDatabaseService(s *Sessions) *DatabaseService {
	return &DatabaseService{sessions: s}
}

func (s *DatabaseService) Schemas(ctx context.Context, id string) ([]string, error) {
	conn, err := s.sessions.Connect(ctx, id)
	if err != nil {
		return nil, err
	}
	return conn.Schemas(ctx)
}

func (s *DatabaseService) Tables(ctx context.Context, id, schema string) ([]db.Table, error) {
	conn, err := s.sessions.Connect(ctx, id)
	if err != nil {
		return nil, err
	}
	return conn.Tables(ctx, schema)
}

func (s *DatabaseService) Columns(ctx context.Context, id, schema, table string) ([]db.Column, error) {
	conn, err := s.sessions.Connect(ctx, id)
	if err != nil {
		return nil, err
	}
	return conn.Columns(ctx, schema, table)
}

func (s *DatabaseService) Query(ctx context.Context, id, sql string, limit int) (Result, error) {
	if limit <= 0 {
		limit = defaultLimit
	}

	conn, err := s.sessions.Connect(ctx, id)
	if err != nil {
		return Result{}, err
	}

	rows, err := conn.Query(ctx, sql)
	if err != nil {
		return Result{}, err
	}
	defer rows.Close()

	res := Result{Columns: rows.Columns(), Rows: [][]any{}}
	for rows.Next() {
		if len(res.Rows) == limit {
			res.Truncated = true
			break
		}
		values, err := rows.Values()
		if err != nil {
			return Result{}, err
		}
		row := make([]any, len(values))
		for i, v := range values {
			row[i] = toCell(v)
		}
		res.Rows = append(res.Rows, row)
	}
	if err := rows.Err(); err != nil {
		return Result{}, err
	}
	return res, nil
}
