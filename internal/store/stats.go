package store

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
)

type TagStat struct {
	Tag    string `db:"tag"    json:"tag"`
	Solved int    `db:"solved" json:"solved"`
	Total  int    `db:"total"  json:"total"`
}

type RatingStat struct {
	Bucket string `json:"bucket"`
	Solved int    `json:"solved"`
	Total  int    `json:"total"`
}

type Stats struct {
	Total    int          `json:"total"`
	Solved   int          `json:"solved"`
	ByTag    []TagStat    `json:"by_tag"`
	ByRating []RatingStat `json:"by_rating"`
}

type ReviewItem struct {
	ID         int64  `db:"id"          json:"id"`
	Platform   string `db:"platform"    json:"platform"`
	ExternalID string `db:"external_id" json:"external_id"`
	Title      string `db:"title"       json:"title"`
	Rating     *int   `db:"rating"      json:"rating"`
	Reason     string `db:"reason"      json:"reason"`
}

type Overview struct {
	TotalTags     int   `json:"total_tags"`
	TotalProblems int   `json:"total_problems"`
	TotalAttempts int   `json:"total_attempts"`
	TopTags       []Tag `json:"top_tags"`
}

// public summary for guests without exposing any user details
func (s *Store) PublicOverview(ctx context.Context) (Overview, error) {
	var ov Overview
	err := s.pool.QueryRow(ctx, `
		SELECT
			(SELECT count(*)::int FROM tags),
			(SELECT count(*)::int FROM problems),
			(SELECT count(*)::int FROM attempts)`).Scan(&ov.TotalTags, &ov.TotalProblems, &ov.TotalAttempts)
	if err != nil {
		return Overview{}, err
	}
	rows, err := s.pool.Query(ctx, tagSelect+" ORDER BY problem_count DESC, t.name ASC LIMIT 6")
	if err != nil {
		return Overview{}, err
	}
	ov.TopTags, err = pgx.CollectRows(rows, pgx.RowToStructByName[Tag])
	if err != nil {
		return Overview{}, err
	}
	ov.TopTags = emptyIfNil(ov.TopTags)
	return ov, nil
}

func (s *Store) Stats(ctx context.Context, userID int64) (Stats, error) {
	var st Stats

	err := s.pool.QueryRow(ctx, `
		SELECT count(*)::int, (count(*) FILTER (WHERE status = 'solved'))::int
		FROM problems WHERE user_id = $1`, userID).Scan(&st.Total, &st.Solved)
	if err != nil {
		return Stats{}, err
	}

	rows, err := s.pool.Query(ctx, `
		SELECT t.name AS tag,
		       (count(*) FILTER (WHERE p.status = 'solved'))::int AS solved,
		       count(*)::int AS total
		FROM problem_tags pt
		JOIN tags t     ON t.id = pt.tag_id
		JOIN problems p ON p.id = pt.problem_id
		WHERE p.user_id = $1
		GROUP BY t.name
		ORDER BY total DESC, tag`, userID)
	if err != nil {
		return Stats{}, err
	}
	st.ByTag, err = pgx.CollectRows(rows, pgx.RowToStructByName[TagStat])
	if err != nil {
		return Stats{}, err
	}
	st.ByTag = emptyIfNil(st.ByTag)

	type bucketRow struct {
		Lo     int `db:"lo"`
		Solved int `db:"solved"`
		Total  int `db:"total"`
	}
	rows, err = s.pool.Query(ctx, `
		SELECT (rating / 200) * 200 AS lo,
		       (count(*) FILTER (WHERE status = 'solved'))::int AS solved,
		       count(*)::int AS total
		FROM problems
		WHERE user_id = $1 AND rating IS NOT NULL
		GROUP BY lo
		ORDER BY lo`, userID)
	if err != nil {
		return Stats{}, err
	}
	buckets, err := pgx.CollectRows(rows, pgx.RowToStructByName[bucketRow])
	if err != nil {
		return Stats{}, err
	}
	st.ByRating = make([]RatingStat, 0, len(buckets))
	for _, b := range buckets {
		st.ByRating = append(st.ByRating, RatingStat{
			Bucket: fmt.Sprintf("%d-%d", b.Lo, b.Lo+199),
			Solved: b.Solved,
			Total:  b.Total,
		})
	}
	return st, nil
}

func (s *Store) Review(ctx context.Context, userID int64) ([]ReviewItem, error) {
	rows, err := s.pool.Query(ctx, `
		WITH last_attempt AS (
			SELECT DISTINCT ON (problem_id) problem_id, verdict, attempted_at
			FROM attempts
			ORDER BY problem_id, attempted_at DESC, id DESC
		)
		SELECT p.id, p.platform, p.external_id, p.title, p.rating,
		       CASE WHEN l.verdict <> 'AC'
		            THEN 'last attempt failed (' || l.verdict || ')'
		            ELSE 'solved ' || extract(day FROM now() - l.attempted_at)::int || ' days ago'
		       END AS reason
		FROM problems p
		JOIN last_attempt l ON l.problem_id = p.id
		WHERE p.user_id = $1
		  AND (l.verdict <> 'AC' OR l.attempted_at < now() - interval '14 days')
		ORDER BY (l.verdict = 'AC'), l.attempted_at`, userID)
	if err != nil {
		return nil, err
	}
	items, err := pgx.CollectRows(rows, pgx.RowToStructByName[ReviewItem])
	return emptyIfNil(items), err
}
