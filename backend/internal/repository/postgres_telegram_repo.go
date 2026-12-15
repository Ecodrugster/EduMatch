package repository

import (
	"context"
	"errors"
	"time"

	"edumatch/internal/domain"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type UserProjectSummary struct {
	ProjectID int64
	Title     string
	Status    string
	RoleTitle string
	Deadline  *time.Time
}

type DeadlineReminderTarget struct {
	ProjectID int64
	Title     string
	Deadline  time.Time
	UserID    int64
}

type TelegramRepo interface {
	CreateLinkToken(ctx context.Context, userID int64, token string, expiresAt time.Time) error
	ConsumeLinkToken(ctx context.Context, token string, now time.Time) (int64, error)
	BindTelegramAccount(ctx context.Context, userID int64, chatID int64, username string) error
	UnbindTelegramAccount(ctx context.Context, userID int64) error
	SetNotificationsEnabled(ctx context.Context, userID int64, enabled bool) error
	GetUserByTelegramChatID(ctx context.Context, chatID int64) (*domain.User, error)
	GetUserTelegramInfo(ctx context.Context, userID int64) (*domain.User, error)

	CreateNotificationLog(ctx context.Context, entry *domain.TelegramNotificationLog) error
	UpdateNotificationLogResult(ctx context.Context, id int64, status string, attempts int, lastErr *string, nextRetryAt *time.Time, sentAt *time.Time) error
	GetNotificationLogByID(ctx context.Context, id int64) (*domain.TelegramNotificationLog, error)
	ListNotificationLogsByUser(ctx context.Context, userID int64, limit int) ([]domain.TelegramNotificationLog, error)
	ListAllNotificationLogs(ctx context.Context, limit int) ([]domain.TelegramNotificationLog, error)
	ListRetryableLogs(ctx context.Context, now time.Time, limit int) ([]domain.TelegramNotificationLog, error)
	HasEventKey(ctx context.Context, eventKey string) (bool, error)

	ListUserProjectsSummary(ctx context.Context, userID int64) ([]UserProjectSummary, error)
	ListPendingInvitesForUser(ctx context.Context, userID int64) ([]domain.Invite, error)
	ListUpcomingDeadlineTargets(ctx context.Context, now time.Time, withinHours int) ([]DeadlineReminderTarget, error)
	ListStalePendingInvites(ctx context.Context, cutoff time.Time) ([]domain.Invite, error)
}

type PostgresTelegramRepo struct {
	pool *pgxpool.Pool
}

func NewPostgresTelegramRepo(pool *pgxpool.Pool) *PostgresTelegramRepo {
	return &PostgresTelegramRepo{pool: pool}
}

func (r *PostgresTelegramRepo) CreateLinkToken(ctx context.Context, userID int64, token string, expiresAt time.Time) error {
	_, err := r.pool.Exec(ctx, `
		INSERT INTO telegram_link_tokens (token, user_id, expires_at, created_at)
		VALUES ($1, $2, $3, NOW())
	`, token, userID, expiresAt)
	return err
}

func (r *PostgresTelegramRepo) ConsumeLinkToken(ctx context.Context, token string, now time.Time) (int64, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return 0, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var id, userID int64
	var expiresAt time.Time
	var usedAt *time.Time
	err = tx.QueryRow(ctx, `
		SELECT id, user_id, expires_at, used_at
		FROM telegram_link_tokens
		WHERE token = $1
		FOR UPDATE
	`, token).Scan(&id, &userID, &expiresAt, &usedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return 0, errors.New("ссылка привязки не найдена")
		}
		return 0, err
	}
	if usedAt != nil {
		return 0, errors.New("эта одноразовая ссылка уже была использована")
	}
	if expiresAt.Before(now) {
		return 0, errors.New("срок действия ссылки привязки истёк, сгенерируйте новую в профиле")
	}

	_, err = tx.Exec(ctx, `UPDATE telegram_link_tokens SET used_at = $1 WHERE id = $2`, now, id)
	if err != nil {
		return 0, err
	}
	if err := tx.Commit(ctx); err != nil {
		return 0, err
	}
	return userID, nil
}

func (r *PostgresTelegramRepo) BindTelegramAccount(ctx context.Context, userID int64, chatID int64, username string) error {
	// Detach chatID from any other user first so unique constraint stays clean
	_, _ = r.pool.Exec(ctx, `UPDATE users SET telegram_chat_id = NULL, telegram_username = NULL WHERE telegram_chat_id = $1 AND id <> $2`, chatID, userID)
	_, err := r.pool.Exec(ctx, `
		UPDATE users
		SET telegram_chat_id = $1, telegram_username = $2, telegram_notifications_enabled = true, updated_at = NOW()
		WHERE id = $3
	`, chatID, username, userID)
	return err
}

func (r *PostgresTelegramRepo) UnbindTelegramAccount(ctx context.Context, userID int64) error {
	_, err := r.pool.Exec(ctx, `
		UPDATE users
		SET telegram_chat_id = NULL, telegram_username = NULL, updated_at = NOW()
		WHERE id = $1
	`, userID)
	return err
}

func (r *PostgresTelegramRepo) SetNotificationsEnabled(ctx context.Context, userID int64, enabled bool) error {
	_, err := r.pool.Exec(ctx, `
		UPDATE users
		SET telegram_notifications_enabled = $1, updated_at = NOW()
		WHERE id = $2
	`, enabled, userID)
	return err
}

func (r *PostgresTelegramRepo) GetUserByTelegramChatID(ctx context.Context, chatID int64) (*domain.User, error) {
	var u domain.User
	err := r.pool.QueryRow(ctx, `
		SELECT id, username, email, COALESCE(role, 'student'), telegram_chat_id, telegram_username, COALESCE(telegram_notifications_enabled, true)
		FROM users
		WHERE telegram_chat_id = $1 AND deleted_at IS NULL
	`, chatID).Scan(&u.ID, &u.Username, &u.Email, &u.Role, &u.TelegramChatID, &u.TelegramUsername, &u.TelegramNotificationsEnabled)
	if err != nil {
		return nil, err
	}
	return &u, nil
}

func (r *PostgresTelegramRepo) GetUserTelegramInfo(ctx context.Context, userID int64) (*domain.User, error) {
	var u domain.User
	err := r.pool.QueryRow(ctx, `
		SELECT id, username, email, COALESCE(role, 'student'), telegram_chat_id, telegram_username, COALESCE(telegram_notifications_enabled, true)
		FROM users
		WHERE id = $1 AND deleted_at IS NULL
	`, userID).Scan(&u.ID, &u.Username, &u.Email, &u.Role, &u.TelegramChatID, &u.TelegramUsername, &u.TelegramNotificationsEnabled)
	if err != nil {
		return nil, err
	}
	return &u, nil
}

func (r *PostgresTelegramRepo) CreateNotificationLog(ctx context.Context, entry *domain.TelegramNotificationLog) error {
	return r.pool.QueryRow(ctx, `
		INSERT INTO telegram_notification_logs
			(user_id, chat_id, event_type, event_key, message_text, reply_markup_json, status, attempts, max_attempts, last_error, next_retry_at, created_at, sent_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, NOW(), $12)
		RETURNING id, created_at
	`, entry.UserID, entry.ChatID, entry.EventType, entry.EventKey, entry.MessageText, entry.ReplyMarkupJSON,
		entry.Status, entry.Attempts, entry.MaxAttempts, entry.LastError, entry.NextRetryAt, entry.SentAt).
		Scan(&entry.ID, &entry.CreatedAt)
}

func (r *PostgresTelegramRepo) UpdateNotificationLogResult(ctx context.Context, id int64, status string, attempts int, lastErr *string, nextRetryAt *time.Time, sentAt *time.Time) error {
	_, err := r.pool.Exec(ctx, `
		UPDATE telegram_notification_logs
		SET status = $1, attempts = $2, last_error = $3, next_retry_at = $4, sent_at = $5
		WHERE id = $6
	`, status, attempts, lastErr, nextRetryAt, sentAt, id)
	return err
}

func (r *PostgresTelegramRepo) GetNotificationLogByID(ctx context.Context, id int64) (*domain.TelegramNotificationLog, error) {
	var entry domain.TelegramNotificationLog
	err := r.pool.QueryRow(ctx, `
		SELECT l.id, l.user_id, COALESCE(u.username, ''), l.chat_id, l.event_type, l.event_key,
		       l.message_text, l.reply_markup_json, l.status, l.attempts, l.max_attempts,
		       l.last_error, l.next_retry_at, l.created_at, l.sent_at
		FROM telegram_notification_logs l
		LEFT JOIN users u ON u.id = l.user_id
		WHERE l.id = $1
	`, id).Scan(
		&entry.ID, &entry.UserID, &entry.Username, &entry.ChatID, &entry.EventType, &entry.EventKey,
		&entry.MessageText, &entry.ReplyMarkupJSON, &entry.Status, &entry.Attempts, &entry.MaxAttempts,
		&entry.LastError, &entry.NextRetryAt, &entry.CreatedAt, &entry.SentAt,
	)
	if err != nil {
		return nil, err
	}
	return &entry, nil
}

func scanLogs(rows pgx.Rows) ([]domain.TelegramNotificationLog, error) {
	logs := []domain.TelegramNotificationLog{}
	for rows.Next() {
		var entry domain.TelegramNotificationLog
		if err := rows.Scan(
			&entry.ID, &entry.UserID, &entry.Username, &entry.ChatID, &entry.EventType, &entry.EventKey,
			&entry.MessageText, &entry.ReplyMarkupJSON, &entry.Status, &entry.Attempts, &entry.MaxAttempts,
			&entry.LastError, &entry.NextRetryAt, &entry.CreatedAt, &entry.SentAt,
		); err != nil {
			return nil, err
		}
		logs = append(logs, entry)
	}
	return logs, nil
}

func (r *PostgresTelegramRepo) ListNotificationLogsByUser(ctx context.Context, userID int64, limit int) ([]domain.TelegramNotificationLog, error) {
	if limit <= 0 {
		limit = 50
	}
	rows, err := r.pool.Query(ctx, `
		SELECT l.id, l.user_id, COALESCE(u.username, ''), l.chat_id, l.event_type, l.event_key,
		       l.message_text, l.reply_markup_json, l.status, l.attempts, l.max_attempts,
		       l.last_error, l.next_retry_at, l.created_at, l.sent_at
		FROM telegram_notification_logs l
		LEFT JOIN users u ON u.id = l.user_id
		WHERE l.user_id = $1
		ORDER BY l.created_at DESC
		LIMIT $2
	`, userID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanLogs(rows)
}

func (r *PostgresTelegramRepo) ListAllNotificationLogs(ctx context.Context, limit int) ([]domain.TelegramNotificationLog, error) {
	if limit <= 0 {
		limit = 100
	}
	rows, err := r.pool.Query(ctx, `
		SELECT l.id, l.user_id, COALESCE(u.username, ''), l.chat_id, l.event_type, l.event_key,
		       l.message_text, l.reply_markup_json, l.status, l.attempts, l.max_attempts,
		       l.last_error, l.next_retry_at, l.created_at, l.sent_at
		FROM telegram_notification_logs l
		LEFT JOIN users u ON u.id = l.user_id
		ORDER BY l.created_at DESC
		LIMIT $1
	`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanLogs(rows)
}

func (r *PostgresTelegramRepo) ListRetryableLogs(ctx context.Context, now time.Time, limit int) ([]domain.TelegramNotificationLog, error) {
	if limit <= 0 {
		limit = 50
	}
	rows, err := r.pool.Query(ctx, `
		SELECT l.id, l.user_id, COALESCE(u.username, ''), l.chat_id, l.event_type, l.event_key,
		       l.message_text, l.reply_markup_json, l.status, l.attempts, l.max_attempts,
		       l.last_error, l.next_retry_at, l.created_at, l.sent_at
		FROM telegram_notification_logs l
		LEFT JOIN users u ON u.id = l.user_id
		WHERE l.status = 'failed'
		  AND l.attempts < l.max_attempts
		  AND l.chat_id <> 0
		  AND (l.next_retry_at IS NULL OR l.next_retry_at <= $1)
		ORDER BY l.created_at ASC
		LIMIT $2
	`, now, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanLogs(rows)
}

func (r *PostgresTelegramRepo) HasEventKey(ctx context.Context, eventKey string) (bool, error) {
	var exists bool
	err := r.pool.QueryRow(ctx, `
		SELECT EXISTS(SELECT 1 FROM telegram_notification_logs WHERE event_key = $1 AND status IN ('sent', 'pending'))
	`, eventKey).Scan(&exists)
	return exists, err
}

func (r *PostgresTelegramRepo) ListUserProjectsSummary(ctx context.Context, userID int64) ([]UserProjectSummary, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT p.id, p.title, COALESCE(p.status, 'open'), 'Автор проекта' as role_title, COALESCE(p.deadline, p.end_date)
		FROM projects p
		WHERE p.owner_id = $1 AND p.deleted_at IS NULL
		UNION
		SELECT p.id, p.title, COALESCE(p.status, 'open'), pr.title as role_title, COALESCE(p.deadline, p.end_date)
		FROM team_members tm
		JOIN projects p ON p.id = tm.project_id
		JOIN project_roles pr ON pr.id = tm.role_id
		WHERE tm.user_id = $1 AND p.deleted_at IS NULL
		ORDER BY 1 DESC
	`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []UserProjectSummary
	for rows.Next() {
		var s UserProjectSummary
		if err := rows.Scan(&s.ProjectID, &s.Title, &s.Status, &s.RoleTitle, &s.Deadline); err != nil {
			return nil, err
		}
		out = append(out, s)
	}
	return out, nil
}

func (r *PostgresTelegramRepo) ListPendingInvitesForUser(ctx context.Context, userID int64) ([]domain.Invite, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT i.id, i.role_id, pr.title, pr.project_id, p.title, i.user_id, u.username, i.direction, i.status, i.created_at
		FROM invites i
		JOIN project_roles pr ON i.role_id = pr.id
		JOIN projects p ON pr.project_id = p.id
		JOIN users u ON i.user_id = u.id
		WHERE i.user_id = $1 AND i.status = 'pending'
		ORDER BY i.created_at DESC
	`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []domain.Invite
	for rows.Next() {
		var inv domain.Invite
		if err := rows.Scan(&inv.ID, &inv.RoleID, &inv.RoleTitle, &inv.ProjectID, &inv.ProjectTitle, &inv.UserID, &inv.Username, &inv.Direction, &inv.Status, &inv.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, inv)
	}
	return out, nil
}

func (r *PostgresTelegramRepo) ListUpcomingDeadlineTargets(ctx context.Context, now time.Time, withinHours int) ([]DeadlineReminderTarget, error) {
	horizon := now.Add(time.Duration(withinHours) * time.Hour)
	rows, err := r.pool.Query(ctx, `
		SELECT DISTINCT p.id, p.title, COALESCE(p.deadline, p.end_date) as dl, target_uid
		FROM projects p
		CROSS JOIN LATERAL (
			SELECT p.owner_id AS target_uid
			UNION
			SELECT tm.user_id AS target_uid FROM team_members tm WHERE tm.project_id = p.id
		) recipients
		WHERE p.deleted_at IS NULL
		  AND COALESCE(p.status, 'open') != 'completed'
		  AND COALESCE(p.deadline, p.end_date) IS NOT NULL
		  AND COALESCE(p.deadline, p.end_date) BETWEEN $1 AND $2
	`, now, horizon)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []DeadlineReminderTarget
	for rows.Next() {
		var t DeadlineReminderTarget
		if err := rows.Scan(&t.ProjectID, &t.Title, &t.Deadline, &t.UserID); err != nil {
			return nil, err
		}
		out = append(out, t)
	}
	return out, nil
}

func (r *PostgresTelegramRepo) ListStalePendingInvites(ctx context.Context, cutoff time.Time) ([]domain.Invite, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT i.id, i.role_id, pr.title, pr.project_id, p.title, i.user_id, u.username, i.direction, i.status, i.created_at
		FROM invites i
		JOIN project_roles pr ON i.role_id = pr.id
		JOIN projects p ON pr.project_id = p.id
		JOIN users u ON i.user_id = u.id
		WHERE i.status = 'pending' AND i.direction = 'invite' AND i.created_at <= $1
	`, cutoff)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []domain.Invite
	for rows.Next() {
		var inv domain.Invite
		if err := rows.Scan(&inv.ID, &inv.RoleID, &inv.RoleTitle, &inv.ProjectID, &inv.ProjectTitle, &inv.UserID, &inv.Username, &inv.Direction, &inv.Status, &inv.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, inv)
	}
	return out, nil
}
