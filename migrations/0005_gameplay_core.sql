ALTER TABLE markets
    ALTER COLUMN creator_id DROP DEFAULT;

ALTER TABLE markets
    ADD COLUMN IF NOT EXISTS closes_at TIMESTAMPTZ,
    ADD COLUMN IF NOT EXISTS resolved_at TIMESTAMPTZ,
    ADD COLUMN IF NOT EXISTS winning_option_id BIGINT,
    ADD COLUMN IF NOT EXISTS total_bet_coins INTEGER NOT NULL DEFAULT 0,
    ADD COLUMN IF NOT EXISTS creator_fee_coins INTEGER NOT NULL DEFAULT 0,
    ADD COLUMN IF NOT EXISTS net_pool_coins INTEGER NOT NULL DEFAULT 0;

CREATE TABLE IF NOT EXISTS market_options (
    id BIGSERIAL PRIMARY KEY,
    market_id BIGINT NOT NULL REFERENCES markets(id) ON DELETE CASCADE,
    position SMALLINT NOT NULL,
    label TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (market_id, position)
);

DO $$
BEGIN
    IF NOT EXISTS (
        SELECT 1
        FROM pg_constraint
        WHERE conname = 'markets_winning_option_fk'
    ) THEN
        ALTER TABLE markets
            ADD CONSTRAINT markets_winning_option_fk
            FOREIGN KEY (winning_option_id)
            REFERENCES market_options(id);
    END IF;
END;
$$;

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

-- atlas:down
DROP TABLE IF EXISTS coin_ledger;
DROP TABLE IF EXISTS daily_allowance_claims;
DROP TABLE IF EXISTS global_settings;
DROP TABLE IF EXISTS market_participations;
ALTER TABLE markets DROP CONSTRAINT IF EXISTS markets_winning_option_fk;
DROP TABLE IF EXISTS market_options;
ALTER TABLE markets
    DROP COLUMN IF EXISTS net_pool_coins,
    DROP COLUMN IF EXISTS creator_fee_coins,
    DROP COLUMN IF EXISTS total_bet_coins,
    DROP COLUMN IF EXISTS winning_option_id,
    DROP COLUMN IF EXISTS resolved_at,
    DROP COLUMN IF EXISTS closes_at;
ALTER TABLE markets
    ALTER COLUMN creator_id SET DEFAULT 1;
