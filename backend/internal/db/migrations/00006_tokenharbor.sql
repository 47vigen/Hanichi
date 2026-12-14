-- +goose Up
-- Token Harbor becomes a first-class provider (fixed base URL), not just an openai_compatible endpoint.
ALTER TABLE ai_settings DROP CONSTRAINT ai_settings_provider_check;
ALTER TABLE ai_settings ADD CONSTRAINT ai_settings_provider_check
    CHECK (provider IN ('tokenharbor', 'anthropic', 'openai', 'google', 'openrouter', 'openai_compatible'));

-- +goose Down
DELETE FROM ai_settings WHERE provider = 'tokenharbor';
ALTER TABLE ai_settings DROP CONSTRAINT ai_settings_provider_check;
ALTER TABLE ai_settings ADD CONSTRAINT ai_settings_provider_check
    CHECK (provider IN ('anthropic', 'openai', 'google', 'openrouter', 'openai_compatible'));
