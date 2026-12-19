-- +goose Up

CREATE TABLE users (
    id            BIGSERIAL PRIMARY KEY,
    username      TEXT        NOT NULL UNIQUE CHECK (username ~ '^[a-z0-9_]{3,30}$'),
    password_hash TEXT        NOT NULL,
    created_at    TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- one-to-one: user_id is primary key and foreign key at once, so max one profile per user
CREATE TABLE profiles (
    user_id           BIGINT      PRIMARY KEY REFERENCES users (id) ON DELETE CASCADE,
    codeforces_handle TEXT        NOT NULL DEFAULT '' CHECK (length(codeforces_handle) <= 24),
    target_rating     INT         CHECK (target_rating BETWEEN 800 AND 3500),
    bio               TEXT        NOT NULL DEFAULT '' CHECK (length(bio) <= 500),
    updated_at        TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE problems (
    id          BIGSERIAL PRIMARY KEY,
    user_id     BIGINT      NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    platform    TEXT        NOT NULL DEFAULT 'codeforces',
    external_id TEXT        NOT NULL,
    title       TEXT        NOT NULL,
    rating      INT         CHECK (rating BETWEEN 800 AND 3500),
    status      TEXT        NOT NULL DEFAULT 'todo'
                            CHECK (status IN ('todo', 'attempted', 'solved')),
    notes       TEXT        NOT NULL DEFAULT '',
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (user_id, platform, external_id)
);

CREATE TABLE attempts (
    id           BIGSERIAL PRIMARY KEY,
    problem_id   BIGINT      NOT NULL REFERENCES problems (id) ON DELETE CASCADE,
    verdict      TEXT        NOT NULL CHECK (verdict IN ('AC', 'WA', 'TLE', 'MLE', 'RE', 'CE')),
    minutes      INT         NOT NULL DEFAULT 0 CHECK (minutes BETWEEN 0 AND 1440),
    attempted_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE tags (
    id          BIGSERIAL PRIMARY KEY,
    name        TEXT        NOT NULL UNIQUE
                            CHECK (name = lower(name) AND length(name) BETWEEN 1 AND 40),
    description TEXT        NOT NULL DEFAULT '',
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- many-to-many: composite pk so the same tag can not be attached twice
CREATE TABLE problem_tags (
    problem_id BIGINT NOT NULL REFERENCES problems (id) ON DELETE CASCADE,
    tag_id     BIGINT NOT NULL REFERENCES tags (id)     ON DELETE CASCADE,
    PRIMARY KEY (problem_id, tag_id)
);

CREATE INDEX attempts_problem_idx ON attempts (problem_id, attempted_at DESC);
CREATE INDEX problem_tags_tag_idx ON problem_tags (tag_id);

-- +goose Down
DROP TABLE problem_tags;
DROP TABLE tags;
DROP TABLE attempts;
DROP TABLE problems;
DROP TABLE profiles;
DROP TABLE users;
