-- name: GetMarketStatsByCreator :one
SELECT
  COUNT(*) AS markets_created,
  COUNT(*) FILTER (WHERE status = 'active') AS markets_active,
  COUNT(*) FILTER (WHERE status = 'closed') AS markets_closed
FROM markets
WHERE creator_id = $1;

-- name: GetBadgeStats :one
SELECT
  EXISTS (
    SELECT 1
    FROM market_participations mp
    CROSS JOIN global_settings gs
    WHERE mp.user_id = $1
      AND mp.bet_amount = gs.max_bet
  ) AS has_big_spender,
  EXISTS (
    SELECT 1
    FROM markets m
    JOIN market_participations my
      ON my.market_id = m.id
     AND my.user_id = $1
     AND my.bet_amount > 0
    JOIN LATERAL (
      SELECT
        COUNT(*) FILTER (WHERE p.bet_amount > 0) AS bettors,
        COUNT(*) FILTER (
          WHERE p.bet_amount > 0
            AND m.winning_option_id IS NOT NULL
            AND p.bet_option_id = m.winning_option_id
        ) AS winners
      FROM market_participations p
      WHERE p.market_id = m.id
    ) w ON TRUE
    WHERE m.resolved_at IS NOT NULL
      AND m.winning_option_id IS NOT NULL
      AND my.bet_option_id = m.winning_option_id
      AND w.bettors > 0
      AND (w.winners::numeric / w.bettors::numeric) < 0.2
  ) AS has_lone_wolf,
  EXISTS (
    SELECT 1
    FROM markets m
    JOIN LATERAL (
      SELECT
        COUNT(*) AS total_votes,
        COUNT(*) FILTER (
          WHERE m.winning_option_id IS NOT NULL
            AND p.vote_option_id = m.winning_option_id
        ) AS winning_votes
      FROM market_participations p
      WHERE p.market_id = m.id
    ) v ON TRUE
    WHERE m.creator_id = $1
      AND m.resolved_at IS NOT NULL
      AND m.winning_option_id IS NOT NULL
      AND v.total_votes > 0
      AND (v.winning_votes::numeric / v.total_votes::numeric) < 0.4
  ) AS has_instigator,
  EXISTS (
    SELECT 1
    FROM markets m
    JOIN market_participations mp ON mp.market_id = m.id
    WHERE m.resolved_at IS NOT NULL
      AND m.winning_option_id IS NOT NULL
      AND mp.user_id = $1
      AND mp.vote_option_id = m.winning_option_id
      AND mp.bet_option_id = m.winning_option_id
  ) AS has_prophet,
  EXISTS (
    SELECT 1
    FROM markets m
    JOIN LATERAL (
      SELECT
        COUNT(*) AS total_votes,
        COUNT(*) FILTER (
          WHERE m.winning_option_id IS NOT NULL
            AND p.vote_option_id = m.winning_option_id
        ) AS winning_votes
      FROM market_participations p
      WHERE p.market_id = m.id
    ) v ON TRUE
    WHERE m.creator_id = $1
      AND m.resolved_at IS NOT NULL
      AND m.winning_option_id IS NOT NULL
      AND v.total_votes > 0
      AND (v.winning_votes::numeric / v.total_votes::numeric) >= 0.9
  ) AS has_captain_obvious,
  COALESCE(EXISTS (
    SELECT 1
    FROM daily_allowance_claims dac
    WHERE dac.user_id = $1
  )
  AND EXISTS (
    SELECT 1
    FROM coin_ledger cl
    WHERE cl.user_id = $1
      AND cl.entry_type = 'bet'
  )
  AND EXISTS (
    SELECT 1
    FROM users u
    JOIN global_settings gs ON gs.id = TRUE
    WHERE u.id = $1
      AND u.coins_balance <= gs.daily_allowance
  ), FALSE)::boolean AS has_philanthropist;

-- name: ListRecentSnipeOutcomes :many
SELECT
  mp.created_at,
  (target.vote_option_id = mp.snipe_option_id) AS success
FROM market_participations mp
JOIN markets m ON m.id = mp.market_id
JOIN market_participations target
  ON target.market_id = mp.market_id
 AND target.user_id = mp.snipe_target_user_id
WHERE mp.user_id = $1
  AND mp.snipe_target_user_id IS NOT NULL
  AND mp.snipe_option_id IS NOT NULL
  AND m.resolved_at IS NOT NULL
ORDER BY mp.created_at DESC
LIMIT $2;
