-- Plan 2 (Core MVP Parity) migration:
-- 1. Club visibility & invite codes
-- 2. Quiz visibility & updated_at
-- 3. Cumulative total_correct_answers on users for achievement evaluation
-- 4. Structured unlock_condition JSONB and icons on default achievements

ALTER TABLE clubs
    ADD COLUMN IF NOT EXISTS visibility VARCHAR(20) NOT NULL DEFAULT 'public',
    ADD COLUMN IF NOT EXISTS invite_code VARCHAR(12);

DO $$
BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM pg_constraint WHERE conname = 'uq_clubs_invite_code'
    ) THEN
        ALTER TABLE clubs ADD CONSTRAINT uq_clubs_invite_code UNIQUE (invite_code);
    END IF;
END $$;

-- Backfill invite codes for any existing clubs missing one
UPDATE clubs
SET invite_code = UPPER(SUBSTRING(MD5(id::text || '-' || name || '-' || RANDOM()::text) FROM 1 FOR 8))
WHERE invite_code IS NULL;

ALTER TABLE quizzes
    ADD COLUMN IF NOT EXISTS is_public BOOLEAN NOT NULL DEFAULT true,
    ADD COLUMN IF NOT EXISTS updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP;

ALTER TABLE users
    ADD COLUMN IF NOT EXISTS total_correct_answers INTEGER NOT NULL DEFAULT 0;

CREATE INDEX IF NOT EXISTS idx_clubs_visibility ON clubs(visibility);
CREATE INDEX IF NOT EXISTS idx_quizzes_club_id ON quizzes(club_id);
CREATE INDEX IF NOT EXISTS idx_quizzes_category ON quizzes(category);

-- Ensure default achievements have icons and machine-readable unlock conditions
INSERT INTO achievements (name, description, icon, unlock_condition, xp_reward)
VALUES
    ('First Win', 'Win your first match', '🏆', '{"metric":"wins","target":1}'::jsonb, 50),
    ('Streak Master', 'Win 5 matches in a row', '🔥', '{"metric":"win_streak","target":5}'::jsonb, 200),
    ('Quiz Creator', 'Create your first quiz', '✍️', '{"metric":"quizzes_created","target":1}'::jsonb, 100),
    ('Social Butterfly', 'Add 10 friends', '🦋', '{"metric":"friends_count","target":10}'::jsonb, 150),
    ('Club Founder', 'Create a club', '🏰', '{"metric":"clubs_created","target":1}'::jsonb, 100),
    ('Trivia Expert', 'Answer 100 questions correctly', '🧠', '{"metric":"correct_answers","target":100}'::jsonb, 300),
    ('Speed Demon', 'Complete a quiz in under 30 seconds', '⚡', '{"metric":"fast_match_seconds","target":30}'::jsonb, 200),
    ('Perfect Score', 'Get 100% on a quiz', '💯', '{"metric":"perfect_quiz","target":1}'::jsonb, 150)
ON CONFLICT (name) DO UPDATE
SET
    description = EXCLUDED.description,
    icon = EXCLUDED.icon,
    unlock_condition = EXCLUDED.unlock_condition,
    xp_reward = EXCLUDED.xp_reward;
