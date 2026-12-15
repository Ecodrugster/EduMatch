package repository

import (
	"context"
	"errors"
	"fmt"
	"time"

	"edumatch/internal/domain"
	"github.com/jackc/pgx/v5/pgxpool"
)

type postgresUserRepo struct {
	pool *pgxpool.Pool
}

// NewPostgresUserRepo creates a UserRepo backed by PostgreSQL.
func NewPostgresUserRepo(pool *pgxpool.Pool) UserRepo {
	return &postgresUserRepo{pool: pool}
}

func (r *postgresUserRepo) Create(ctx context.Context, u *domain.User) error {
	if u == nil {
		return errors.New("user is nil")
	}
	role := u.Role
	if role == "" {
		role = "student"
	}
	query := `INSERT INTO users (username, email, password_hash, role, portfolio_url, skills, bio, avatar_url, telegram_notifications_enabled, created_at, updated_at)
        VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, NOW(), NOW())
        RETURNING id, created_at, updated_at`
	err := r.pool.QueryRow(ctx, query, u.Username, u.Email, u.Password, role, u.PortfolioURL, u.Skills, u.Bio, u.AvatarURL, true).
		Scan(&u.ID, &u.CreatedAt, &u.UpdatedAt)
	if err != nil {
		return err
	}
	u.Role = role
	return nil
}

func (r *postgresUserRepo) GetByEmail(ctx context.Context, email string) (*domain.User, error) {
	query := `SELECT id, username, email, password_hash, COALESCE(role, 'student'), COALESCE(portfolio_url, ''), skills, COALESCE(bio, ''), avatar_url, avg_peer_score, telegram_chat_id, telegram_username, COALESCE(telegram_notifications_enabled, true), created_at, updated_at, deleted_at
        FROM users WHERE email=$1 AND deleted_at IS NULL`
	var u domain.User
	var deletedAt *time.Time
	err := r.pool.QueryRow(ctx, query, email).Scan(
		&u.ID, &u.Username, &u.Email, &u.Password, &u.Role, &u.PortfolioURL, &u.Skills, &u.Bio, &u.AvatarURL, &u.AvgPeerScore, &u.TelegramChatID, &u.TelegramUsername, &u.TelegramNotificationsEnabled, &u.CreatedAt, &u.UpdatedAt, &deletedAt,
	)
	if err != nil {
		return nil, err
	}
	u.DeletedAt = deletedAt
	return &u, nil
}

func (r *postgresUserRepo) GetByID(ctx context.Context, id int64) (*domain.User, error) {
	query := `SELECT id, username, email, password_hash, COALESCE(role, 'student'), COALESCE(portfolio_url, ''), skills, COALESCE(bio, ''), avatar_url, avg_peer_score, telegram_chat_id, telegram_username, COALESCE(telegram_notifications_enabled, true), created_at, updated_at, deleted_at
        FROM users WHERE id=$1 AND deleted_at IS NULL`
	var u domain.User
	var deletedAt *time.Time
	err := r.pool.QueryRow(ctx, query, id).Scan(
		&u.ID, &u.Username, &u.Email, &u.Password, &u.Role, &u.PortfolioURL, &u.Skills, &u.Bio, &u.AvatarURL, &u.AvgPeerScore, &u.TelegramChatID, &u.TelegramUsername, &u.TelegramNotificationsEnabled, &u.CreatedAt, &u.UpdatedAt, &deletedAt,
	)
	if err != nil {
		return nil, err
	}
	u.DeletedAt = deletedAt
	return &u, nil
}

func (r *postgresUserRepo) UpdateProfile(ctx context.Context, u *domain.User) error {
	if u == nil {
		return errors.New("user is nil")
	}
	query := `UPDATE users SET skills = $1, bio = $2, portfolio_url = $3, updated_at = NOW() WHERE id = $4 AND deleted_at IS NULL`
	cmdTag, err := r.pool.Exec(ctx, query, u.Skills, u.Bio, u.PortfolioURL, u.ID)
	if err != nil {
		return err
	}
	if cmdTag.RowsAffected() == 0 {
		return errors.New("no rows updated")
	}
	return nil
}

func (r *postgresUserRepo) UpdateAvatar(ctx context.Context, id int64, avatarURL string) error {
	query := `UPDATE users SET avatar_url = $1::text, updated_at = NOW() WHERE id = $2::bigint AND deleted_at IS NULL`
	cmdTag, err := r.pool.Exec(ctx, query, avatarURL, id)
	if err != nil {
		fmt.Printf("[postgresUserRepo.UpdateAvatar] Query failed: %v\n", err)
		return err
	}
	if cmdTag.RowsAffected() == 0 {
		return errors.New("no rows updated")
	}
	return nil
}

func (r *postgresUserRepo) Delete(ctx context.Context, id int64) error {
	query := `UPDATE users SET deleted_at = NOW() WHERE id=$1 AND deleted_at IS NULL`
	cmdTag, err := r.pool.Exec(ctx, query, id)
	if err != nil {
		return err
	}
	if cmdTag.RowsAffected() == 0 {
		return errors.New("no rows updated")
	}
	return nil
}

func (r *postgresUserRepo) List(ctx context.Context, skills []string) ([]*domain.User, error) {
	base := `SELECT id, username, email, COALESCE(role, 'student'), COALESCE(portfolio_url, ''), skills, COALESCE(bio, ''), avatar_url, avg_peer_score, created_at, updated_at FROM users WHERE deleted_at IS NULL`
	args := []any{}

	if len(skills) > 0 {
		base += ` AND skills && $1`
		args = append(args, skills)
	}

	rows, err := r.pool.Query(ctx, base, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var results []*domain.User
	for rows.Next() {
		var u domain.User
		if err := rows.Scan(&u.ID, &u.Username, &u.Email, &u.Role, &u.PortfolioURL, &u.Skills, &u.Bio, &u.AvatarURL, &u.AvgPeerScore, &u.CreatedAt, &u.UpdatedAt); err != nil {
			return nil, err
		}
		results = append(results, &u)
	}
	return results, nil
}
