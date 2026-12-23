-- Plan 3 (Gameplay Expansion & LLM Quiz Generation) migration:
-- 1. Support private party room codes, hosts, and club-scoped matches
-- 2. Track AI-generated quizzes and source prompts
-- 3. Add default_model and updated_at to llm_api_keys

ALTER TABLE matches
    ADD COLUMN IF NOT EXISTS room_code VARCHAR(10),
    ADD COLUMN IF NOT EXISTS host_id INTEGER REFERENCES users(id) ON DELETE SET NULL,
    ADD COLUMN IF NOT EXISTS club_id INTEGER REFERENCES clubs(id) ON DELETE SET NULL;

ALTER TABLE quizzes
    ADD COLUMN IF NOT EXISTS ai_generated BOOLEAN NOT NULL DEFAULT false,
    ADD COLUMN IF NOT EXISTS source_prompt TEXT;

ALTER TABLE llm_api_keys
    ADD COLUMN IF NOT EXISTS default_model VARCHAR(100) DEFAULT '',
    ADD COLUMN IF NOT EXISTS updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP;

CREATE INDEX IF NOT EXISTS idx_matches_room_code ON matches(room_code);
CREATE INDEX IF NOT EXISTS idx_llm_api_keys_user_id ON llm_api_keys(user_id);
