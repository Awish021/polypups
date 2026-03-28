-- name: CreateMarketOption :one
INSERT INTO market_options (market_id, position, label)
VALUES ($1, $2, $3)
RETURNING id, market_id, position, label, created_at;

-- name: ListMarketOptionsBySlug :many
SELECT o.id, o.market_id, o.position, o.label, o.created_at
FROM market_options o
JOIN markets m ON m.id = o.market_id
WHERE m.slug = $1
ORDER BY o.position ASC;

-- name: ListMarketOptionsByMarketID :many
SELECT id, market_id, position, label, created_at
FROM market_options
WHERE market_id = $1
ORDER BY position ASC;

-- name: UpsertParticipation :one
INSERT INTO market_participations (
  market_id,
  user_id,
  vote_option_id,
  bet_option_id,
  bet_amount,
  snipe_target_user_id,
  snipe_option_id
)
VALUES ($1, $2, $3, $4, $5, $6, $7)
ON CONFLICT (market_id, user_id)
DO UPDATE SET
  vote_option_id = EXCLUDED.vote_option_id,
  bet_option_id = EXCLUDED.bet_option_id,
  bet_amount = EXCLUDED.bet_amount,
  snipe_target_user_id = EXCLUDED.snipe_target_user_id,
  snipe_option_id = EXCLUDED.snipe_option_id,
  updated_at = now()
RETURNING id, market_id, user_id, vote_option_id, bet_option_id, bet_amount, snipe_target_user_id, snipe_option_id, created_at, updated_at;

-- name: GetParticipation :one
SELECT id, market_id, user_id, vote_option_id, bet_option_id, bet_amount, snipe_target_user_id, snipe_option_id, created_at, updated_at
FROM market_participations
WHERE market_id = $1 AND user_id = $2
LIMIT 1;

-- name: ListParticipationsByMarketID :many
SELECT id, market_id, user_id, vote_option_id, bet_option_id, bet_amount, snipe_target_user_id, snipe_option_id, created_at, updated_at
FROM market_participations
WHERE market_id = $1;

-- name: CreateCoinLedgerEntry :one
INSERT INTO coin_ledger (user_id, market_id, entry_type, amount)
VALUES ($1, $2, $3, $4)
RETURNING id, user_id, market_id, entry_type, amount, created_at;

-- name: ListCoinLedgerByMarket :many
SELECT id, user_id, market_id, entry_type, amount, created_at
FROM coin_ledger
WHERE market_id = $1
ORDER BY created_at ASC;

-- name: CreateDailyAllowanceClaim :one
INSERT INTO daily_allowance_claims (user_id, claim_date, amount)
VALUES ($1, $2, $3)
ON CONFLICT (user_id, claim_date) DO NOTHING
RETURNING id, user_id, claim_date, amount, created_at;

-- name: SetMarketResolution :one
UPDATE markets
SET winning_option_id = $2,
    total_bet_coins = $3,
    creator_fee_coins = $4,
    net_pool_coins = $5,
    resolved_at = now(),
    updated_at = now()
WHERE id = $1
RETURNING id, slug, title, description, status, creator_id, closes_at, resolved_at, winning_option_id, total_bet_coins, creator_fee_coins, net_pool_coins, created_at, updated_at;
