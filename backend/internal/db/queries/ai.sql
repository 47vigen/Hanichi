-- name: ListAISettings :many
SELECT user_id, tier, provider, model, base_url, api_key_ciphertext, api_key_hint, key_version, updated_at
FROM ai_settings
WHERE user_id = $1;

-- name: GetAISetting :one
SELECT user_id, tier, provider, model, base_url, api_key_ciphertext, api_key_hint, key_version, updated_at
FROM ai_settings
WHERE user_id = $1 AND tier = $2;

-- name: UpsertAISetting :one
INSERT INTO ai_settings (
    user_id, tier, provider, model, base_url, api_key_ciphertext, api_key_hint, key_version, updated_at
) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, now())
ON CONFLICT (user_id, tier) DO UPDATE SET
    provider           = EXCLUDED.provider,
    model              = EXCLUDED.model,
    base_url           = EXCLUDED.base_url,
    api_key_ciphertext = EXCLUDED.api_key_ciphertext,
    api_key_hint       = EXCLUDED.api_key_hint,
    key_version        = EXCLUDED.key_version,
    updated_at         = now()
RETURNING user_id, tier, provider, model, base_url, api_key_ciphertext, api_key_hint, key_version, updated_at;

-- name: UpdateAISettingModel :one
UPDATE ai_settings
SET model = $3, base_url = $4, updated_at = now()
WHERE user_id = $1 AND tier = $2
RETURNING user_id, tier, provider, model, base_url, api_key_ciphertext, api_key_hint, key_version, updated_at;

-- name: DeleteAISetting :exec
DELETE FROM ai_settings WHERE user_id = $1 AND tier = $2;

-- name: ListAIUsageToday :many
SELECT tier, requests FROM ai_usage
WHERE user_id = $1 AND day = $2;

-- name: ReserveAIRequest :one
-- Atomically takes one request from the daily quota; no row means the limit is reached.
INSERT INTO ai_usage (user_id, day, tier, requests)
VALUES ($1, $2, $3, 1)
ON CONFLICT (user_id, day, tier) DO UPDATE SET requests = ai_usage.requests + 1
WHERE ai_usage.requests < sqlc.arg(daily_limit)::int
RETURNING requests;

-- name: CountAIRequest :exec
INSERT INTO ai_usage (user_id, day, tier, requests)
VALUES ($1, $2, $3, 1)
ON CONFLICT (user_id, day, tier) DO UPDATE SET requests = ai_usage.requests + 1;

-- name: AddAITokens :exec
UPDATE ai_usage
SET tokens_in = tokens_in + $4, tokens_out = tokens_out + $5
WHERE user_id = $1 AND day = $2 AND tier = $3;
