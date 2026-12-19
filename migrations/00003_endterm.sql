-- +goose Up

ALTER TABLE problems
    ADD COLUMN IF NOT EXISTS updated_at TIMESTAMPTZ NOT NULL DEFAULT now();

CREATE TABLE IF NOT EXISTS revoked_tokens (
    token_hash TEXT        PRIMARY KEY,
    expires_at TIMESTAMPTZ NOT NULL
);

CREATE INDEX IF NOT EXISTS revoked_tokens_exp_idx ON revoked_tokens (expires_at);
CREATE INDEX IF NOT EXISTS problems_user_created_idx ON problems (user_id, created_at DESC);

-- +goose Down
DROP INDEX IF EXISTS problems_user_created_idx;
DROP INDEX IF EXISTS revoked_tokens_exp_idx;
DROP TABLE IF EXISTS revoked_tokens;
ALTER TABLE problems DROP COLUMN IF EXISTS updated_at;
