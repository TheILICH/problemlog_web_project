package store

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
)

type Profile struct {
	CodeforcesHandle string    `json:"codeforces_handle"`
	TargetRating     *int      `json:"target_rating"`
	Bio              string    `json:"bio"`
	UpdatedAt        time.Time `json:"updated_at"`
}

type User struct {
	ID        int64     `json:"id"`
	Username  string    `json:"username"`
	CreatedAt time.Time `json:"created_at"`
	Profile   Profile   `json:"profile"`
}

type ProfileInput struct {
	CodeforcesHandle string
	TargetRating     *int
	Bio              string
}

const userSelect = `
	SELECT u.id, u.username, u.created_at,
	       pr.codeforces_handle, pr.target_rating, pr.bio, pr.updated_at
	FROM users u
	JOIN profiles pr ON pr.user_id = u.id`

func scanUser(row pgx.Row) (User, error) {
	var u User
	err := row.Scan(&u.ID, &u.Username, &u.CreatedAt,
		&u.Profile.CodeforcesHandle, &u.Profile.TargetRating, &u.Profile.Bio, &u.Profile.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return User{}, ErrUserNotFound
	}
	return u, err
}

func getUser(ctx context.Context, q dbtx, id int64) (User, error) {
	return scanUser(q.QueryRow(ctx, userSelect+" WHERE u.id = $1", id))
}

func (s *Store) GetUser(ctx context.Context, id int64) (User, error) {
	return getUser(ctx, s.pool, id)
}

func (s *Store) UserExists(ctx context.Context, id int64) (bool, error) {
	var ok bool
	err := s.pool.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM users WHERE id = $1)`, id).Scan(&ok)
	return ok, err
}

func (s *Store) RevokeToken(ctx context.Context, tokenHash string, expiresAt time.Time) error {
	// clean expired rows while inserting so table stays small
	_, _ = s.pool.Exec(ctx, `DELETE FROM revoked_tokens WHERE expires_at < now()`)
	_, err := s.pool.Exec(ctx, `
		INSERT INTO revoked_tokens (token_hash, expires_at) VALUES ($1, $2)
		ON CONFLICT (token_hash) DO NOTHING`, tokenHash, expiresAt)
	return err
}

func (s *Store) IsTokenRevoked(ctx context.Context, tokenHash string) (bool, error) {
	var revoked bool
	err := s.pool.QueryRow(ctx, `
		SELECT EXISTS (SELECT 1 FROM revoked_tokens WHERE token_hash = $1 AND expires_at > now())`,
		tokenHash).Scan(&revoked)
	return revoked, err
}

func (s *Store) CreateUser(ctx context.Context, username, passwordHash string) (User, error) {
	var u User
	err := s.inTx(ctx, func(tx pgx.Tx) error {
		var id int64
		err := tx.QueryRow(ctx, `
			INSERT INTO users (username, password_hash) VALUES ($1, $2)
			RETURNING id`, username, passwordHash).Scan(&id)
		if isUniqueViolation(err) {
			return ErrUsernameTaken
		}
		if err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `INSERT INTO profiles (user_id) VALUES ($1)`, id); err != nil {
			return err
		}
		u, err = getUser(ctx, tx, id)
		return err
	})
	return u, err
}

func (s *Store) GetCredentials(ctx context.Context, username string) (int64, string, error) {
	var id int64
	var hash string
	err := s.pool.QueryRow(ctx, `SELECT id, password_hash FROM users WHERE username = $1`, username).Scan(&id, &hash)
	if errors.Is(err, pgx.ErrNoRows) {
		return 0, "", ErrUserNotFound
	}
	return id, hash, err
}

func (s *Store) GetPasswordHash(ctx context.Context, id int64) (string, error) {
	var hash string
	err := s.pool.QueryRow(ctx, `SELECT password_hash FROM users WHERE id = $1`, id).Scan(&hash)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", ErrUserNotFound
	}
	return hash, err
}

func (s *Store) UpdateUsername(ctx context.Context, id int64, username string) (User, error) {
	tag, err := s.pool.Exec(ctx, `UPDATE users SET username = $2 WHERE id = $1`, id, username)
	if isUniqueViolation(err) {
		return User{}, ErrUsernameTaken
	}
	if err != nil {
		return User{}, err
	}
	if tag.RowsAffected() == 0 {
		return User{}, ErrUserNotFound
	}
	return getUser(ctx, s.pool, id)
}

func (s *Store) UpdatePassword(ctx context.Context, id int64, passwordHash string) error {
	tag, err := s.pool.Exec(ctx, `UPDATE users SET password_hash = $2 WHERE id = $1`, id, passwordHash)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrUserNotFound
	}
	return nil
}

func (s *Store) UpdateProfile(ctx context.Context, id int64, in ProfileInput) (User, error) {
	tag, err := s.pool.Exec(ctx, `
		UPDATE profiles SET
			codeforces_handle = $2,
			target_rating     = $3,
			bio               = $4,
			updated_at        = now()
		WHERE user_id = $1`, id, in.CodeforcesHandle, in.TargetRating, in.Bio)
	if err != nil {
		return User{}, err
	}
	if tag.RowsAffected() == 0 {
		return User{}, ErrUserNotFound
	}
	return getUser(ctx, s.pool, id)
}

func (s *Store) DeleteUser(ctx context.Context, id int64) error {
	tag, err := s.pool.Exec(ctx, `DELETE FROM users WHERE id = $1`, id)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrUserNotFound
	}
	return nil
}
