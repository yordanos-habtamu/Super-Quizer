-- OAuth linked accounts (Google, Facebook) & user-approved post-match social shares

ALTER TABLE users ALTER COLUMN password_hash DROP NOT NULL;
ALTER TABLE users ALTER COLUMN password_hash SET DEFAULT '';

CREATE TABLE IF NOT EXISTS oauth_accounts (
    id SERIAL PRIMARY KEY,
    user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    provider VARCHAR(32) NOT NULL,
    provider_user_id VARCHAR(255) NOT NULL,
    provider_email VARCHAR(255) DEFAULT '',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    UNIQUE (provider, provider_user_id),
    UNIQUE (user_id, provider)
);

CREATE INDEX IF NOT EXISTS idx_oauth_accounts_user_id ON oauth_accounts(user_id);

CREATE TABLE IF NOT EXISTS match_shares (
    id SERIAL PRIMARY KEY,
    token VARCHAR(32) UNIQUE NOT NULL,
    match_id INTEGER REFERENCES matches(id) ON DELETE SET NULL,
    user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    platform VARCHAR(24) NOT NULL DEFAULT 'general',
    outcome VARCHAR(24) NOT NULL DEFAULT 'win',
    quiz_title VARCHAR(200) NOT NULL DEFAULT 'quibble Match',
    category VARCHAR(64) DEFAULT '',
    score INTEGER NOT NULL DEFAULT 0,
    accuracy INTEGER NOT NULL DEFAULT 0,
    correct_count INTEGER NOT NULL DEFAULT 0,
    total_questions INTEGER NOT NULL DEFAULT 0,
    xp_earned INTEGER NOT NULL DEFAULT 0,
    elo_delta INTEGER NOT NULL DEFAULT 0,
    opponent_name VARCHAR(100) DEFAULT '',
    opponent_score INTEGER NOT NULL DEFAULT 0,
    caption TEXT NOT NULL DEFAULT '',
    show_opponent BOOLEAN NOT NULL DEFAULT TRUE,
    show_elo BOOLEAN NOT NULL DEFAULT TRUE,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_match_shares_user_id ON match_shares(user_id);
CREATE INDEX IF NOT EXISTS idx_match_shares_match_id ON match_shares(match_id);
