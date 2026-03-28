-- This schema is a snapshot used by sqlc. Keep it in sync with the migrations.

CREATE TABLE IF NOT EXISTS groups (
    id BIGSERIAL PRIMARY KEY,
    name TEXT NOT NULL,
    slug TEXT NOT NULL UNIQUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS users (
    id BIGSERIAL PRIMARY KEY,
    group_id BIGINT REFERENCES groups(id),
    email TEXT NOT NULL UNIQUE,
    password_hash TEXT NOT NULL,
    role TEXT NOT NULL DEFAULT 'user',
    avatar_emoji TEXT NOT NULL,
    coins_balance INTEGER NOT NULL DEFAULT 10,
    streak INTEGER NOT NULL DEFAULT 0,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT users_role_check CHECK (role IN ('user', 'admin'))
);

CREATE TABLE IF NOT EXISTS markets (
    id BIGSERIAL PRIMARY KEY,
    slug TEXT NOT NULL UNIQUE,
    title TEXT NOT NULL,
    description TEXT NOT NULL,
    status TEXT NOT NULL DEFAULT 'draft',
    creator_id BIGINT REFERENCES users(id) NOT NULL,
    closes_at TIMESTAMPTZ,
    resolved_at TIMESTAMPTZ,
    winning_option_id BIGINT,
    total_bet_coins INTEGER NOT NULL DEFAULT 0,
    creator_fee_coins INTEGER NOT NULL DEFAULT 0,
    net_pool_coins INTEGER NOT NULL DEFAULT 0,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT markets_status_check CHECK (status IN ('draft', 'active', 'closed'))
);

CREATE TABLE IF NOT EXISTS market_options (
    id BIGSERIAL PRIMARY KEY,
    market_id BIGINT NOT NULL REFERENCES markets(id) ON DELETE CASCADE,
    position SMALLINT NOT NULL,
    label TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (market_id, position)
);

ALTER TABLE markets
    ADD CONSTRAINT markets_winning_option_fk
    FOREIGN KEY (winning_option_id)
    REFERENCES market_options(id);

CREATE TABLE IF NOT EXISTS market_participations (
    id BIGSERIAL PRIMARY KEY,
    market_id BIGINT NOT NULL REFERENCES markets(id) ON DELETE CASCADE,
    user_id BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    vote_option_id BIGINT NOT NULL REFERENCES market_options(id),
    bet_option_id BIGINT NOT NULL REFERENCES market_options(id),
    bet_amount INTEGER NOT NULL,
    snipe_target_user_id BIGINT REFERENCES users(id),
    snipe_option_id BIGINT REFERENCES market_options(id),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (market_id, user_id),
    CONSTRAINT market_participations_bet_amount_check CHECK (bet_amount >= 0)
);

CREATE TABLE IF NOT EXISTS global_settings (
    id BOOLEAN PRIMARY KEY DEFAULT TRUE,
    default_question_duration_minutes INTEGER NOT NULL DEFAULT 1440,
    min_bet INTEGER NOT NULL DEFAULT 5,
    max_bet INTEGER NOT NULL DEFAULT 100,
    creator_fee_percent INTEGER NOT NULL DEFAULT 10,
    daily_allowance INTEGER NOT NULL DEFAULT 10,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT global_settings_singleton CHECK (id = TRUE),
    CONSTRAINT global_settings_duration_check CHECK (default_question_duration_minutes >= 1),
    CONSTRAINT global_settings_min_bet_check CHECK (min_bet >= 0),
    CONSTRAINT global_settings_max_bet_check CHECK (max_bet >= min_bet),
    CONSTRAINT global_settings_fee_check CHECK (creator_fee_percent >= 0 AND creator_fee_percent <= 50),
    CONSTRAINT global_settings_allowance_check CHECK (daily_allowance >= 0)
);

INSERT INTO global_settings (id)
VALUES (TRUE)
ON CONFLICT (id) DO NOTHING;

CREATE TABLE IF NOT EXISTS daily_allowance_claims (
    id BIGSERIAL PRIMARY KEY,
    user_id BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    claim_date DATE NOT NULL,
    amount INTEGER NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (user_id, claim_date)
);

CREATE TABLE IF NOT EXISTS coin_ledger (
    id BIGSERIAL PRIMARY KEY,
    user_id BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    market_id BIGINT REFERENCES markets(id) ON DELETE SET NULL,
    entry_type TEXT NOT NULL,
    amount INTEGER NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT coin_ledger_type_check CHECK (entry_type IN ('allowance', 'bet', 'payout', 'refund', 'creator_fee'))
);

CREATE UNIQUE INDEX IF NOT EXISTS markets_active_unique
  ON markets (status)
  WHERE status = 'active';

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
    UNIQUE(user_id, badge_id)
);
