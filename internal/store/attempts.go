package store

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
)

type Attempt struct {
	ID          int64     `db:"id"           json:"id"`
	ProblemID   int64     `db:"problem_id"   json:"problem_id"`
	Verdict     string    `db:"verdict"      json:"verdict"`
	Minutes     int       `db:"minutes"      json:"minutes"`
	AttemptedAt time.Time `db:"attempted_at" json:"attempted_at"`
}

type NewAttempt struct {
	Verdict     string
	Minutes     int
	AttemptedAt *time.Time
}

type AttemptResult struct {
	Attempt
	ProblemStatus string `json:"problem_status"`
}

func (s *Store) ListAttempts(ctx context.Context, userID, problemID int64) ([]Attempt, error) {
	ok, err := problemExists(ctx, s.pool, userID, problemID)
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, ErrProblemNotFound
	}
	rows, err := s.pool.Query(ctx, `
		SELECT id, problem_id, verdict, minutes, attempted_at
		FROM attempts WHERE problem_id = $1
		ORDER BY attempted_at DESC, id DESC`, problemID)
	if err != nil {
		return nil, err
	}
	attempts, err := pgx.CollectRows(rows, pgx.RowToStructByName[Attempt])
	return emptyIfNil(attempts), err
}

func (s *Store) AddAttempt(ctx context.Context, userID, problemID int64, in NewAttempt) (AttemptResult, error) {
	var res AttemptResult
	err := s.inTx(ctx, func(tx pgx.Tx) error {
		err := tx.QueryRow(ctx, `
			UPDATE problems
			SET status = CASE WHEN $2::text = 'AC' THEN 'solved'
			                  WHEN status = 'todo'  THEN 'attempted'
			                  ELSE status END,
			    updated_at = now()
			WHERE id = $1 AND user_id = $3
			RETURNING status`, problemID, in.Verdict, userID).Scan(&res.ProblemStatus)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrProblemNotFound
		}
		if err != nil {
			return err
		}

		rows, err := tx.Query(ctx, `
			INSERT INTO attempts (problem_id, verdict, minutes, attempted_at)
			VALUES ($1, $2, $3, COALESCE($4, now()))
			RETURNING id, problem_id, verdict, minutes, attempted_at`,
			problemID, in.Verdict, in.Minutes, in.AttemptedAt)
		if err != nil {
			return err
		}
		res.Attempt, err = pgx.CollectOneRow(rows, pgx.RowToStructByName[Attempt])
		return err
	})
	return res, err
}

func (s *Store) DeleteAttempt(ctx context.Context, userID, problemID, attemptID int64) error {
	return s.inTx(ctx, func(tx pgx.Tx) error {
		tag, err := tx.Exec(ctx, `
			DELETE FROM attempts a USING problems p
			WHERE a.id = $1 AND a.problem_id = $2 AND p.id = a.problem_id AND p.user_id = $3`,
			attemptID, problemID, userID)
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			ok, err := problemExists(ctx, tx, userID, problemID)
			if err != nil {
				return err
			}
			if !ok {
				return ErrProblemNotFound
			}
			return ErrAttemptNotFound
		}
		_, err = tx.Exec(ctx, `
			UPDATE problems p SET status = CASE
				WHEN EXISTS (SELECT 1 FROM attempts a WHERE a.problem_id = p.id AND a.verdict = 'AC') THEN 'solved'
				WHEN EXISTS (SELECT 1 FROM attempts a WHERE a.problem_id = p.id) THEN 'attempted'
				ELSE 'todo' END,
				updated_at = now()
			WHERE p.id = $1`, problemID)
		return err
	})
}
