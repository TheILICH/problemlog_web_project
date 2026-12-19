package store

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	ErrNotFound = errors.New("not found")
	ErrConflict = errors.New("already exists")
)

type Error struct {
	Kind error
	Msg  string
}

func (e *Error) Error() string { return e.Msg }
func (e *Error) Unwrap() error { return e.Kind }

var (
	ErrProblemNotFound = &Error{ErrNotFound, "problem not found"}
	ErrAttemptNotFound = &Error{ErrNotFound, "attempt not found for this problem"}
	ErrTagNotFound     = &Error{ErrNotFound, "tag not found"}
	ErrTagNotAttached  = &Error{ErrNotFound, "tag is not attached to this problem"}
	ErrUserNotFound    = &Error{ErrNotFound, "user not found"}
	ErrProblemExists   = &Error{ErrConflict, "a problem with this platform and external_id already exists"}
	ErrTagExists       = &Error{ErrConflict, "a tag with this name already exists"}
	ErrUsernameTaken   = &Error{ErrConflict, "this username is already taken"}
)

type Page[T any] struct {
	Items      []T `json:"items"`
	Page       int `json:"page"`
	Limit      int `json:"limit"`
	Total      int `json:"total"`
	TotalPages int `json:"total_pages"`
}

func makePage[T any](items []T, page, limit, total int) Page[T] {
	pages := 0
	if total > 0 {
		pages = (total + limit - 1) / limit
	}
	return Page[T]{
		Items:      emptyIfNil(items),
		Page:       page,
		Limit:      limit,
		Total:      total,
		TotalPages: pages,
	}
}

type dbtx interface {
	Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error)
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}

type Store struct {
	pool *pgxpool.Pool
}

func New(pool *pgxpool.Pool) *Store { return &Store{pool: pool} }

func (s *Store) Ping(ctx context.Context) error { return s.pool.Ping(ctx) }

func (s *Store) inTx(ctx context.Context, fn func(tx pgx.Tx) error) error {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx) //nolint:errcheck
	if err := fn(tx); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

func isUniqueViolation(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "23505"
}

func problemExists(ctx context.Context, q dbtx, userID, id int64) (bool, error) {
	var ok bool
	err := q.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM problems WHERE id = $1 AND user_id = $2)`, id, userID).Scan(&ok)
	return ok, err
}

func tagExists(ctx context.Context, q dbtx, id int64) (bool, error) {
	var ok bool
	err := q.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM tags WHERE id = $1)`, id).Scan(&ok)
	return ok, err
}

func emptyIfNil[T any](s []T) []T {
	if s == nil {
		return []T{}
	}
	return s
}
