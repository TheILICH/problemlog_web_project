package store

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
)

type Tag struct {
	ID           int64     `db:"id"            json:"id"`
	Name         string    `db:"name"          json:"name"`
	Description  string    `db:"description"   json:"description"`
	ProblemCount int       `db:"problem_count" json:"problem_count"`
	CreatedAt    time.Time `db:"created_at"    json:"created_at"`
}

type NewTag struct {
	Name        string
	Description string
}

type TagPatch struct {
	Name        *string
	Description *string
}

type TagFilter struct {
	Search string
	Sort   string
	Order  string
	Page   int
	Limit  int
}

const tagSelect = `
	SELECT t.id, t.name, t.description,
	       (SELECT count(*) FROM problem_tags pt WHERE pt.tag_id = t.id)::int AS problem_count,
	       t.created_at
	FROM tags t`

func tagOrderBy(sort, order string) string {
	dir := "ASC"
	if order == "desc" {
		dir = "DESC"
	}
	switch sort {
	case "problem_count":
		return fmt.Sprintf("problem_count %s, t.name ASC", dir)
	case "created_at":
		return fmt.Sprintf("t.created_at %s, t.name ASC", dir)
	default:
		return fmt.Sprintf("t.name %s", dir)
	}
}

func (s *Store) ListTags(ctx context.Context, f TagFilter) (Page[Tag], error) {
	if f.Page < 1 {
		f.Page = 1
	}
	if f.Limit < 1 {
		f.Limit = 12
	}

	var conds []string
	var args []any
	if f.Search != "" {
		n := len(args) + 1
		args = append(args, "%"+f.Search+"%")
		conds = append(conds, fmt.Sprintf("(t.name ILIKE $%d OR t.description ILIKE $%d)", n, n))
	}

	where := ""
	if len(conds) > 0 {
		where = " WHERE " + strings.Join(conds, " AND ")
	}

	var total int
	if err := s.pool.QueryRow(ctx, "SELECT count(*)::int FROM tags t"+where, args...).Scan(&total); err != nil {
		return Page[Tag]{}, err
	}

	offset := (f.Page - 1) * f.Limit
	dataArgs := append(append([]any{}, args...), f.Limit, offset)
	query := fmt.Sprintf("%s%s ORDER BY %s LIMIT $%d OFFSET $%d",
		tagSelect, where, tagOrderBy(f.Sort, f.Order), len(args)+1, len(args)+2)

	rows, err := s.pool.Query(ctx, query, dataArgs...)
	if err != nil {
		return Page[Tag]{}, err
	}
	tags, err := pgx.CollectRows(rows, pgx.RowToStructByName[Tag])
	if err != nil {
		return Page[Tag]{}, err
	}
	return makePage(tags, f.Page, f.Limit, total), nil
}

func (s *Store) GetTag(ctx context.Context, id int64) (Tag, error) {
	return getTag(ctx, s.pool, id)
}

func getTag(ctx context.Context, q dbtx, id int64) (Tag, error) {
	rows, err := q.Query(ctx, tagSelect+" WHERE t.id = $1", id)
	if err != nil {
		return Tag{}, err
	}
	t, err := pgx.CollectOneRow(rows, pgx.RowToStructByName[Tag])
	if errors.Is(err, pgx.ErrNoRows) {
		return Tag{}, ErrTagNotFound
	}
	return t, err
}

func (s *Store) CreateTag(ctx context.Context, in NewTag) (Tag, error) {
	var id int64
	err := s.pool.QueryRow(ctx, `
		INSERT INTO tags (name, description) VALUES ($1, $2)
		RETURNING id`, in.Name, in.Description).Scan(&id)
	if isUniqueViolation(err) {
		return Tag{}, ErrTagExists
	}
	if err != nil {
		return Tag{}, err
	}
	return getTag(ctx, s.pool, id)
}

func (s *Store) UpdateTag(ctx context.Context, id int64, patch TagPatch) (Tag, error) {
	var gotID int64
	err := s.pool.QueryRow(ctx, `
		UPDATE tags SET
			name        = COALESCE($2, name),
			description = COALESCE($3, description)
		WHERE id = $1
		RETURNING id`, id, patch.Name, patch.Description).Scan(&gotID)
	switch {
	case errors.Is(err, pgx.ErrNoRows):
		return Tag{}, ErrTagNotFound
	case isUniqueViolation(err):
		return Tag{}, ErrTagExists
	case err != nil:
		return Tag{}, err
	}
	return getTag(ctx, s.pool, id)
}

func (s *Store) DeleteTag(ctx context.Context, id int64) error {
	tag, err := s.pool.Exec(ctx, "DELETE FROM tags WHERE id = $1", id)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrTagNotFound
	}
	return nil
}

func (s *Store) ListTagProblems(ctx context.Context, userID, tagID int64, f ProblemFilter) (Page[Problem], error) {
	ok, err := tagExists(ctx, s.pool, tagID)
	if err != nil {
		return Page[Problem]{}, err
	}
	if !ok {
		return Page[Problem]{}, ErrTagNotFound
	}
	f.TagID = tagID
	return s.ListProblems(ctx, userID, f)
}

func (s *Store) ListProblemTags(ctx context.Context, userID, problemID int64) ([]Tag, error) {
	ok, err := problemExists(ctx, s.pool, userID, problemID)
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, ErrProblemNotFound
	}
	rows, err := s.pool.Query(ctx, tagSelect+`
		WHERE EXISTS (SELECT 1 FROM problem_tags pt WHERE pt.tag_id = t.id AND pt.problem_id = $1)
		ORDER BY t.name`, problemID)
	if err != nil {
		return nil, err
	}
	tags, err := pgx.CollectRows(rows, pgx.RowToStructByName[Tag])
	return emptyIfNil(tags), err
}

func (s *Store) AttachTag(ctx context.Context, userID, problemID, tagID int64) (Problem, error) {
	var p Problem
	err := s.inTx(ctx, func(tx pgx.Tx) error {
		if ok, err := problemExists(ctx, tx, userID, problemID); err != nil || !ok {
			return orNotFound(err, ErrProblemNotFound)
		}
		if ok, err := tagExists(ctx, tx, tagID); err != nil || !ok {
			return orNotFound(err, ErrTagNotFound)
		}
		if _, err := tx.Exec(ctx, `
			INSERT INTO problem_tags (problem_id, tag_id) VALUES ($1, $2)
			ON CONFLICT DO NOTHING`, problemID, tagID); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `UPDATE problems SET updated_at = now() WHERE id = $1`, problemID); err != nil {
			return err
		}
		var err error
		p, err = getProblem(ctx, tx, userID, problemID)
		return err
	})
	return p, err
}

func (s *Store) DetachTag(ctx context.Context, userID, problemID, tagID int64) error {
	tag, err := s.pool.Exec(ctx, `
		DELETE FROM problem_tags pt USING problems p
		WHERE pt.problem_id = $1 AND pt.tag_id = $2 AND p.id = pt.problem_id AND p.user_id = $3`,
		problemID, tagID, userID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() > 0 {
		_, _ = s.pool.Exec(ctx, `UPDATE problems SET updated_at = now() WHERE id = $1`, problemID)
		return nil
	}
	if ok, err := problemExists(ctx, s.pool, userID, problemID); err != nil || !ok {
		return orNotFound(err, ErrProblemNotFound)
	}
	if ok, err := tagExists(ctx, s.pool, tagID); err != nil || !ok {
		return orNotFound(err, ErrTagNotFound)
	}
	return ErrTagNotAttached
}

func orNotFound(err, notFound error) error {
	if err != nil {
		return err
	}
	return notFound
}
