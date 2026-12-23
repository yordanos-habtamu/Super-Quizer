-- Plan 4 (Competitive Depth, Analytics & Social Polish) migration:
-- 1. ELO/MMR rating on users and elo_delta on match_players
-- 2. Seasons table + default active season
-- 3. Seasonal leaderboard indexes

ALTER TABLE users
    ADD COLUMN IF NOT EXISTS elo_rating INTEGER NOT NULL DEFAULT 1000;

ALTER TABLE match_players
    ADD COLUMN IF NOT EXISTS elo_delta INTEGER NOT NULL DEFAULT 0;

CREATE INDEX IF NOT EXISTS idx_users_elo_rating ON users(elo_rating DESC);

CREATE TABLE IF NOT EXISTS seasons (
    id SERIAL PRIMARY KEY,
    name VARCHAR(50) UNIQUE NOT NULL,
    starts_at TIMESTAMP NOT NULL,
    ends_at TIMESTAMP NOT NULL,
    is_active BOOLEAN NOT NULL DEFAULT false,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- Seed default Season 1 if no season exists yet
INSERT INTO seasons (name, starts_at, ends_at, is_active)
SELECT 'Season 1', CURRENT_TIMESTAMP, CURRENT_TIMESTAMP + INTERVAL '90 days', true
WHERE NOT EXISTS (SELECT 1 FROM seasons);

CREATE INDEX IF NOT EXISTS idx_leaderboards_seasonal
    ON leaderboards(leaderboard_type, season, score DESC);
