-- name: GetGlobalSettings :one
SELECT
  id,
  default_question_duration_minutes,
  min_bet,
  max_bet,
  creator_fee_percent,
  daily_allowance,
  updated_at
FROM global_settings
WHERE id = TRUE
LIMIT 1;

-- name: UpdateGlobalSettings :one
UPDATE global_settings
SET default_question_duration_minutes = $1,
    min_bet = $2,
    max_bet = $3,
    creator_fee_percent = $4,
    daily_allowance = $5,
    updated_at = now()
WHERE id = TRUE
RETURNING
  id,
  default_question_duration_minutes,
  min_bet,
  max_bet,
  creator_fee_percent,
  daily_allowance,
  updated_at;
