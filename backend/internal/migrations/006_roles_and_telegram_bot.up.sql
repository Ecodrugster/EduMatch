-- Migration 006: User Roles (RBAC), Portfolio URL, and Telegram Bot Invites & Notifications

-- 1. User roles, portfolio, and Telegram binding fields
ALTER TABLE users ADD COLUMN IF NOT EXISTS role VARCHAR(30) NOT NULL DEFAULT 'student';
ALTER TABLE users ADD COLUMN IF NOT EXISTS portfolio_url TEXT NOT NULL DEFAULT '';
ALTER TABLE users ADD COLUMN IF NOT EXISTS telegram_chat_id BIGINT;
ALTER TABLE users ADD COLUMN IF NOT EXISTS telegram_username VARCHAR(100);
ALTER TABLE users ADD COLUMN IF NOT EXISTS telegram_notifications_enabled BOOLEAN NOT NULL DEFAULT TRUE;

DO $$
BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM pg_constraint WHERE conname = 'chk_users_role'
    ) THEN
        ALTER TABLE users ADD CONSTRAINT chk_users_role
            CHECK (role IN ('student', 'author', 'curator', 'admin'));
    END IF;
END $$;

CREATE UNIQUE INDEX IF NOT EXISTS idx_users_telegram_chat_id
    ON users(telegram_chat_id) WHERE telegram_chat_id IS NOT NULL;

-- 2. One-time Telegram link tokens
CREATE TABLE IF NOT EXISTS telegram_link_tokens (
    id BIGSERIAL PRIMARY KEY,
    token VARCHAR(128) NOT NULL UNIQUE,
    user_id BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    expires_at TIMESTAMPTZ NOT NULL,
    used_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_tg_link_tokens_user ON telegram_link_tokens(user_id);
CREATE INDEX IF NOT EXISTS idx_tg_link_tokens_expires ON telegram_link_tokens(expires_at);

-- 3. Telegram notification delivery journal with retry support
CREATE TABLE IF NOT EXISTS telegram_notification_logs (
    id BIGSERIAL PRIMARY KEY,
    user_id BIGINT REFERENCES users(id) ON DELETE SET NULL,
    chat_id BIGINT NOT NULL DEFAULT 0,
    event_type VARCHAR(50) NOT NULL,
    event_key VARCHAR(200),
    message_text TEXT NOT NULL,
    reply_markup_json TEXT,
    status VARCHAR(20) NOT NULL DEFAULT 'pending' CHECK (status IN ('pending', 'sent', 'failed', 'skipped')),
    attempts INT NOT NULL DEFAULT 0,
    max_attempts INT NOT NULL DEFAULT 3,
    last_error TEXT,
    next_retry_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    sent_at TIMESTAMPTZ
);

CREATE INDEX IF NOT EXISTS idx_tg_logs_user ON telegram_notification_logs(user_id, created_at DESC);
CREATE INDEX IF NOT EXISTS idx_tg_logs_retry ON telegram_notification_logs(status, next_retry_at);
CREATE INDEX IF NOT EXISTS idx_tg_logs_event_key ON telegram_notification_logs(event_key) WHERE event_key IS NOT NULL;
