ALTER TABLE users
    ADD COLUMN IF NOT EXISTS coins_balance INTEGER NOT NULL DEFAULT 10,
    ADD COLUMN IF NOT EXISTS streak INTEGER NOT NULL DEFAULT 0;

ALTER TABLE markets
    ADD COLUMN IF NOT EXISTS creator_id BIGINT REFERENCES users(id) NOT NULL DEFAULT 1;

CREATE INDEX IF NOT EXISTS idx_markets_creator_id ON markets(creator_id);

CREATE TABLE IF NOT EXISTS badges (
    id TEXT PRIMARY KEY,
    title TEXT NOT NULL,
    description TEXT NOT NULL,
    tier TEXT NOT NULL,
    icon TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS user_badges (
    id BIGSERIAL PRIMARY KEY,
    user_id BIGINT NOT NULL REFERENCES users(id),
    badge_id TEXT NOT NULL REFERENCES badges(id),
    awarded_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (user_id, badge_id)
);

CREATE INDEX IF NOT EXISTS idx_user_badges_user ON user_badges(user_id);

-- atlas:down
ALTER TABLE users DROP COLUMN IF EXISTS coins_balance;
ALTER TABLE users DROP COLUMN IF EXISTS streak;
ALTER TABLE markets DROP COLUMN IF EXISTS creator_id;
DROP INDEX IF EXISTS idx_markets_creator_id;
DROP TABLE IF EXISTS user_badges;
DROP TABLE IF EXISTS badges;
