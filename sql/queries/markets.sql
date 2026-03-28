-- name: CreateMarket :one
INSERT INTO markets (slug, title, description, status, creator_id)
VALUES ($1, $2, $3, $4, $5)
RETURNING id, slug, title, description, status, creator_id, closes_at, resolved_at, winning_option_id, total_bet_coins, creator_fee_coins, net_pool_coins, created_at, updated_at;

-- name: UpdateMarket :one
UPDATE markets
SET title = $2,
    description = $3,
    updated_at = now()
WHERE slug = $1
RETURNING id, slug, title, description, status, creator_id, closes_at, resolved_at, winning_option_id, total_bet_coins, creator_fee_coins, net_pool_coins, created_at, updated_at;

-- name: UpdateMarketStatus :one
UPDATE markets
SET status = $2,
    updated_at = now()
WHERE slug = $1
RETURNING id, slug, title, description, status, creator_id, closes_at, resolved_at, winning_option_id, total_bet_coins, creator_fee_coins, net_pool_coins, created_at, updated_at;

-- name: ActivateMarket :one
UPDATE markets
SET status = 'active',
    closes_at = $2,
    updated_at = now()
WHERE slug = $1
RETURNING id, slug, title, description, status, creator_id, closes_at, resolved_at, winning_option_id, total_bet_coins, creator_fee_coins, net_pool_coins, created_at, updated_at;

-- name: DeleteMarket :one
DELETE FROM markets
WHERE slug = $1
RETURNING id, slug, title, description, status, creator_id, closes_at, resolved_at, winning_option_id, total_bet_coins, creator_fee_coins, net_pool_coins, created_at, updated_at;

-- name: GetActiveMarket :one
SELECT
  id,
  slug,
  title,
  description,
  status,
  creator_id,
  closes_at,
  resolved_at,
  winning_option_id,
  total_bet_coins,
  creator_fee_coins,
  net_pool_coins,
  created_at,
  updated_at
FROM markets
WHERE status = 'active'
LIMIT 1;

-- name: ListMarkets :many
SELECT
  id,
  slug,
  title,
  description,
  status,
  creator_id,
  closes_at,
  resolved_at,
  winning_option_id,
  total_bet_coins,
  creator_fee_coins,
  net_pool_coins,
  created_at,
  updated_at
FROM markets
ORDER BY created_at DESC;

-- name: GetMarket :one
SELECT
  id,
  slug,
  title,
  description,
  status,
  creator_id,
  closes_at,
  resolved_at,
  winning_option_id,
  total_bet_coins,
  creator_fee_coins,
  net_pool_coins,
  created_at,
  updated_at
FROM markets
WHERE slug = $1
LIMIT 1;

-- name: GetMarketForUpdate :one
SELECT
  id,
  slug,
  title,
  description,
  status,
  creator_id,
  closes_at,
  resolved_at,
  winning_option_id,
  total_bet_coins,
  creator_fee_coins,
  net_pool_coins,
  created_at,
  updated_at
FROM markets
WHERE slug = $1
FOR UPDATE;

-- name: GetActiveMarketForUpdate :one
SELECT
  id,
  slug,
  title,
  description,
  status,
  creator_id,
  closes_at,
  resolved_at,
  winning_option_id,
  total_bet_coins,
  creator_fee_coins,
  net_pool_coins,
  created_at,
  updated_at
FROM markets
WHERE status = 'active'
LIMIT 1
FOR UPDATE;
