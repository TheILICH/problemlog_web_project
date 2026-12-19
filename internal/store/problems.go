package store

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
)

type Problem struct {
	ID         int64     `db:"id"          json:"id"`
	Platform   string    `db:"platform"    json:"platform"`
	ExternalID string    `db:"external_id" json:"external_id"`
	Title      string    `db:"title"       json:"title"`
	Rating     *int      `db:"rating"      json:"rating"`
	Tags       []string  `db:"tags"        json:"tags"`
	Status     string    `db:"status"      json:"status"`
	Notes      string    `db:"notes"       json:"notes"`
	CreatedAt  time.Time `db:"created_at"  json:"created_at"`
	UpdatedAt  time.Time `db:"updated_at"  json:"updated_at"`
}

type NewProblem struct {
	Platform   string
	ExternalID string
	Title      string
	Rating     *int
	Tags       []string
	Status     string
	Notes      string
}

type ProblemPatch struct {
	Title  *string
	Rating *int
	Tags   *[]string
	Status *string
	Notes  *string
}

type ProblemFilter struct {
	Search    string
	Tag       string
	TagID     int64
	Status    string
	MinRating *int
	MaxRating *int
	Sort      string
	Order     string
	Page      int
	Limit     int
}

const problemSelect = `
	SELECT p.id, p.platform, p.external_id, p.title, p.rating,
	       COALESCE((SELECT array_agg(t.name ORDER BY t.name)
	                 FROM problem_tags pt
	                 JOIN tags t ON t.id = pt.tag_id
	                 WHERE pt.problem_id = p.id), '{}') AS tags,
	       p.status, p.notes, p.created_at, p.updated_at
	FROM problems p`

func problemOrderBy(sort, order string) string {
	dir := "DESC"
	if order == "asc" {
		dir = "ASC"
	}
	switch sort {
	case "rating":
		return fmt.Sprintf("p.rating %s NULLS LAST, p.id DESC", dir)
	case "title":
		return fmt.Sprintf("lower(p.title) %s, p.id DESC", dir)
	case "external_id":
		return fmt.Sprintf("p.external_id %s, p.id DESC", dir)
	case "status":
		return fmt.Sprintf("p.status %s, p.id DESC", dir)
	case "updated_at":
		return fmt.Sprintf("p.updated_at %s, p.id DESC", dir)
	case "id":
		return fmt.Sprintf("p.id %s", dir)
	default:
		return fmt.Sprintf("p.created_at %s, p.id %s", dir, dir)
	}
}

func (s *Store) ListProblems(ctx context.Context, userID int64, f ProblemFilter) (Page[Problem], error) {
	if f.Page < 1 {
		f.Page = 1
	}
	if f.Limit < 1 {
		f.Limit = 10
	}

	conds := []string{"p.user_id = $1"}
	args := []any{userID}
	add := func(format string, value any) {
		args = append(args, value)
		conds = append(conds, fmt.Sprintf(format, len(args)))
	}
	if f.Search != "" {
		// reuse one placeholder across title, external_id and notes
		n := len(args) + 1
		args = append(args, "%"+f.Search+"%")
		conds = append(conds, fmt.Sprintf("(p.title ILIKE $%d OR p.external_id ILIKE $%d OR p.notes ILIKE $%d)", n, n, n))
	}
	if f.Tag != "" {
		add(`EXISTS (SELECT 1 FROM problem_tags pt JOIN tags t ON t.id = pt.tag_id
		             WHERE pt.problem_id = p.id AND t.name = $%d)`, f.Tag)
	}
	if f.TagID != 0 {
		add(`EXISTS (SELECT 1 FROM problem_tags pt WHERE pt.problem_id = p.id AND pt.tag_id = $%d)`, f.TagID)
	}
	if f.Status != "" {
		add("p.status = $%d", f.Status)
	}
	if f.MinRating != nil {
		add("p.rating >= $%d", *f.MinRating)
	}
	if f.MaxRating != nil {
		add("p.rating <= $%d", *f.MaxRating)
	}

	where := strings.Join(conds, " AND ")

	var total int
	if err := s.pool.QueryRow(ctx, "SELECT count(*)::int FROM problems p WHERE "+where, args...).Scan(&total); err != nil {
		return Page[Problem]{}, err
	}

	offset := (f.Page - 1) * f.Limit
	dataArgs := append(append([]any{}, args...), f.Limit, offset)
	query := fmt.Sprintf("%s WHERE %s ORDER BY %s LIMIT $%d OFFSET $%d",
		problemSelect, where, problemOrderBy(f.Sort, f.Order), len(args)+1, len(args)+2)

	rows, err := s.pool.Query(ctx, query, dataArgs...)
	if err != nil {
		return Page[Problem]{}, err
	}
	problems, err := pgx.CollectRows(rows, pgx.RowToStructByName[Problem])
	if err != nil {
		return Page[Problem]{}, err
	}
	return makePage(problems, f.Page, f.Limit, total), nil
}

func (s *Store) GetProblem(ctx context.Context, userID, id int64) (Problem, error) {
	return getProblem(ctx, s.pool, userID, id)
}

func getProblem(ctx context.Context, q dbtx, userID, id int64) (Problem, error) {
	rows, err := q.Query(ctx, problemSelect+" WHERE p.id = $1 AND p.user_id = $2", id, userID)
	if err != nil {
		return Problem{}, err
	}
	p, err := pgx.CollectOneRow(rows, pgx.RowToStructByName[Problem])
	if errors.Is(err, pgx.ErrNoRows) {
		return Problem{}, ErrProblemNotFound
	}
	return p, err
}

func (s *Store) CreateProblem(ctx context.Context, userID int64, in NewProblem) (Problem, error) {
	var p Problem
	err := s.inTx(ctx, func(tx pgx.Tx) error {
		var id int64
		err := tx.QueryRow(ctx, `
			INSERT INTO problems (user_id, platform, external_id, title, rating, notes)
			VALUES ($1, $2, $3, $4, $5, $6)
			RETURNING id`,
			userID, in.Platform, in.ExternalID, in.Title, in.Rating, in.Notes).Scan(&id)
		if isUniqueViolation(err) {
			return ErrProblemExists
		}
		if err != nil {
			return err
		}
		if err := setProblemTags(ctx, tx, id, in.Tags); err != nil {
			return err
		}
		p, err = getProblem(ctx, tx, userID, id)
		return err
	})
	return p, err
}

func (s *Store) ReplaceProblem(ctx context.Context, userID, id int64, in NewProblem) (Problem, error) {
	var p Problem
	err := s.inTx(ctx, func(tx pgx.Tx) error {
		tag, err := tx.Exec(ctx, `
			UPDATE problems SET
				platform = $3, external_id = $4, title = $5,
				rating = $6, status = $7, notes = $8, updated_at = now()
			WHERE id = $1 AND user_id = $2`,
			id, userID, in.Platform, in.ExternalID, in.Title, in.Rating, in.Status, in.Notes)
		if isUniqueViolation(err) {
			return ErrProblemExists
		}
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return ErrProblemNotFound
		}
		if err := setProblemTags(ctx, tx, id, in.Tags); err != nil {
			return err
		}
		p, err = getProblem(ctx, tx, userID, id)
		return err
	})
	return p, err
}

func (s *Store) UpdateProblem(ctx context.Context, userID, id int64, patch ProblemPatch) (Problem, error) {
	var p Problem
	err := s.inTx(ctx, func(tx pgx.Tx) error {
		// coalesce keeps the old value when the patch field is null
		tag, err := tx.Exec(ctx, `
			UPDATE problems SET
				title      = COALESCE($3, title),
				rating     = COALESCE($4, rating),
				status     = COALESCE($5, status),
				notes      = COALESCE($6, notes),
				updated_at = now()
			WHERE id = $1 AND user_id = $2`,
			id, userID, patch.Title, patch.Rating, patch.Status, patch.Notes)
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return ErrProblemNotFound
		}
		if patch.Tags != nil {
			if err := setProblemTags(ctx, tx, id, *patch.Tags); err != nil {
				return err
			}
		}
		p, err = getProblem(ctx, tx, userID, id)
		return err
	})
	return p, err
}

func (s *Store) DeleteProblem(ctx context.Context, userID, id int64) error {
	tag, err := s.pool.Exec(ctx, "DELETE FROM problems WHERE id = $1 AND user_id = $2", id, userID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrProblemNotFound
	}
	return nil
}

func setProblemTags(ctx context.Context, q dbtx, problemID int64, names []string) error {
	if _, err := q.Exec(ctx, `DELETE FROM problem_tags WHERE problem_id = $1`, problemID); err != nil {
		return err
	}
	if len(names) == 0 {
		return nil
	}
	if _, err := q.Exec(ctx, `
		INSERT INTO tags (name) SELECT unnest($1::text[])
		ON CONFLICT (name) DO NOTHING`, names); err != nil {
		return err
	}
	_, err := q.Exec(ctx, `
		INSERT INTO problem_tags (problem_id, tag_id)
		SELECT $1, id FROM tags WHERE name = ANY($2::text[])`, problemID, names)
	return err
}
