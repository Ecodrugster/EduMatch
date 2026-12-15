-- Down Migration 006: Rollback User Roles, Portfolio URL, and Telegram Bot tables

DROP TABLE IF EXISTS telegram_notification_logs;
DROP TABLE IF EXISTS telegram_link_tokens;

DROP INDEX IF EXISTS idx_users_telegram_chat_id;

ALTER TABLE users DROP CONSTRAINT IF EXISTS chk_users_role;
ALTER TABLE users DROP COLUMN IF EXISTS telegram_notifications_enabled;
ALTER TABLE users DROP COLUMN IF EXISTS telegram_username;
ALTER TABLE users DROP COLUMN IF EXISTS telegram_chat_id;
ALTER TABLE users DROP COLUMN IF EXISTS portfolio_url;
ALTER TABLE users DROP COLUMN IF EXISTS role;
