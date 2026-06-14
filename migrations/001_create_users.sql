-- Users table: multi-tenant configuration
CREATE TABLE IF NOT EXISTS users (
    id              INTEGER PRIMARY KEY,       -- Telegram user ID
    role            TEXT NOT NULL DEFAULT 'user',
    preferred_model TEXT NOT NULL DEFAULT 'gemini-2.0-flash',
    daily_limit     INTEGER NOT NULL DEFAULT 50,
    rate_limit_sec  INTEGER NOT NULL DEFAULT 2,
    created_at      TEXT NOT NULL DEFAULT (datetime('now')),
    daily_count     INTEGER NOT NULL DEFAULT 0
);

-- Admin seed (replace with your Telegram ID)
INSERT OR IGNORE INTO users (id, role, daily_limit, rate_limit_sec)
VALUES (0, 'admin', -1, 0);
