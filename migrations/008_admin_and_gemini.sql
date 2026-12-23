-- Add platform admin role flag to users and migrate default Gemini model to gemini-3.5-flash

ALTER TABLE users
    ADD COLUMN IF NOT EXISTS is_admin BOOLEAN NOT NULL DEFAULT false;

CREATE INDEX IF NOT EXISTS idx_users_is_admin ON users(is_admin) WHERE is_admin = true;

UPDATE llm_api_keys
SET default_model = 'gemini-3.5-flash', updated_at = CURRENT_TIMESTAMP
WHERE provider = 'gemini' AND default_model = 'gemini-2.5-flash';
