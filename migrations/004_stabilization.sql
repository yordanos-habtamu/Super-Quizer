-- Stabilization migration:
-- 1. Track cumulative total_xp separately from current-level xp progress
-- 2. Deduplicate achievements and add a UNIQUE constraint on achievements.name

ALTER TABLE users
    ADD COLUMN IF NOT EXISTS total_xp INTEGER NOT NULL DEFAULT 0;

-- Backfill total_xp for existing users based on level formula (100 * level per level)
-- Sum of thresholds for levels 1..(level-1) is 50 * (level - 1) * level
UPDATE users
SET total_xp = xp + (50 * (level - 1) * level)
WHERE total_xp = 0 AND (xp > 0 OR level > 1);

CREATE INDEX IF NOT EXISTS idx_users_total_xp ON users(total_xp DESC);

-- Deduplicate achievements while preserving any user_achievements references
DO $$
BEGIN
    -- Point any user_achievements referencing duplicate achievement rows to the canonical (min id) row
    UPDATE user_achievements ua
    SET achievement_id = keep.min_id
    FROM achievements a
    JOIN (
        SELECT name, MIN(id) AS min_id
        FROM achievements
        GROUP BY name
    ) keep ON a.name = keep.name
    WHERE ua.achievement_id = a.id
      AND a.id <> keep.min_id
      AND NOT EXISTS (
          SELECT 1 FROM user_achievements existing
          WHERE existing.user_id = ua.user_id AND existing.achievement_id = keep.min_id
      );

    -- Remove duplicate achievement rows (cascades any duplicate user_achievements)
    DELETE FROM achievements a
    USING (
        SELECT name, MIN(id) AS min_id
        FROM achievements
        GROUP BY name
    ) keep
    WHERE a.name = keep.name AND a.id <> keep.min_id;

    -- Add unique constraint on achievements.name if it does not already exist
    IF NOT EXISTS (
        SELECT 1 FROM pg_constraint WHERE conname = 'uq_achievements_name'
    ) THEN
        ALTER TABLE achievements ADD CONSTRAINT uq_achievements_name UNIQUE (name);
    END IF;
END $$;
