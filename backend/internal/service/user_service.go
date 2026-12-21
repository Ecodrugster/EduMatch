package service

import (
	"context"
	"errors"
	"log"
	"strings"

	"edumatch/config"
	"edumatch/internal/domain"
	"edumatch/internal/repository"
	"edumatch/pkg/jwt_util"
	"github.com/go-playground/validator/v10"
	"github.com/redis/go-redis/v9"
	"golang.org/x/crypto/bcrypt"
)

var (
	ErrValidation = errors.New("validation error")
	ErrConflict   = errors.New("conflict error")
)

type UserService struct {
	repo     repository.UserRepo
	cfg      *config.Config
	redis    *redis.Client
	validate *validator.Validate
}

func NewUserService(repo repository.UserRepo, cfg *config.Config, redisClient *redis.Client) *UserService {
	return &UserService{repo: repo, cfg: cfg, redis: redisClient, validate: validator.New()}
}

func formatValidationError(err error) error {
	var ve validator.ValidationErrors
	if errors.As(err, &ve) && len(ve) > 0 {
		fe := ve[0]
		switch fe.Field() {
		case "Username":
			return errors.Join(ErrValidation, errors.New("Имя пользователя должно содержать от 3 до 30 символов"))
		case "Email":
			return errors.Join(ErrValidation, errors.New("Укажите корректный email адрес"))
		case "Password":
			return errors.Join(ErrValidation, errors.New("Пароль должен содержать минимум 8 символов"))
		case "Role":
			return errors.Join(ErrValidation, errors.New("Недопустимая роль пользователя (доступны: student, author, curator)"))
		}
	}
	return errors.Join(ErrValidation, err)
}

func (s *UserService) Register(ctx context.Context, in domain.SignUpInput) (int64, error) {
	in.Username = strings.TrimSpace(in.Username)
	in.Email = strings.ToLower(strings.TrimSpace(in.Email))
	in.Role = strings.ToLower(strings.TrimSpace(in.Role))
	if in.Role == "" {
		in.Role = "student"
	}

	if err := s.validate.Struct(in); err != nil {
		return 0, formatValidationError(err)
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(in.Password), bcrypt.DefaultCost)
	if err != nil {
		return 0, err
	}
	user := &domain.User{
		Username:                     in.Username,
		Email:                        in.Email,
		Password:                     string(hash),
		Role:                         in.Role,
		PortfolioURL:                 strings.TrimSpace(in.PortfolioURL),
		Skills:                       in.Skills,
		Bio:                          strings.TrimSpace(in.Bio),
		TelegramNotificationsEnabled: true,
	}
	if err := s.repo.Create(ctx, user); err != nil {
		if strings.Contains(strings.ToLower(err.Error()), "unique") || strings.Contains(err.Error(), "23505") {
			return 0, errors.Join(ErrConflict, errors.New("Пользователь с таким email уже зарегистрирован"))
		}
		return 0, err
	}
	return user.ID, nil
}

func (s *UserService) Login(ctx context.Context, in domain.SignInInput) (accessToken string, refreshToken string, err error) {
	in.Email = strings.ToLower(strings.TrimSpace(in.Email))
	if err := s.validate.Struct(in); err != nil {
		return "", "", formatValidationError(err)
	}

	user, err := s.repo.GetByEmail(ctx, in.Email)
	if err != nil {
		return "", "", errors.New("Неверный email или пароль")
	}

	if err = bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(in.Password)); err != nil {
		return "", "", errors.New("Неверный email или пароль")
	}

	role := user.Role
	if role == "" {
		role = "student"
	}

	accessToken, err = jwt_util.GenerateAccessTokenWithRole(s.cfg, user.ID, role)
	if err != nil {
		return "", "", err
	}
	refreshToken, err = jwt_util.GenerateRefreshTokenWithRole(s.cfg, user.ID, role)
	if err != nil {
		return "", "", err
	}

	key := "refresh:" + refreshToken
	if s.redis != nil {
		if err = s.redis.Set(ctx, key, user.ID, s.cfg.RefreshTokenExpiry()).Err(); err != nil {
			return "", "", err
		}
	} else {
		log.Printf("⚠️ Mocking Redis Set for user %d", user.ID)
	}
	return accessToken, refreshToken, nil
}

func (s *UserService) RefreshAccess(ctx context.Context, refreshToken string) (string, error) {
	userID, role, err := jwt_util.ValidateRefreshTokenClaims(s.cfg, refreshToken)
	if err != nil {
		return "", err
	}

	key := "refresh:" + refreshToken
	var storedID int64
	if s.redis != nil {
		storedID, err = s.redis.Get(ctx, key).Int64()
		if err != nil {
			return "", errors.New("refresh token not recognized")
		}
	} else {
		storedID = userID
	}

	if storedID != userID {
		return "", errors.New("refresh token user mismatch")
	}

	if user, err := s.repo.GetByID(ctx, userID); err == nil && user.Role != "" {
		role = user.Role
	}

	return jwt_util.GenerateAccessTokenWithRole(s.cfg, userID, role)
}

func (s *UserService) GetProfile(ctx context.Context, userID int64) (*domain.User, error) {
	user, err := s.repo.GetByID(ctx, userID)
	if err != nil {
		return nil, err
	}
	user.Password = ""
	return user, nil
}

func (s *UserService) UpdateProfile(ctx context.Context, userID int64, skills []string, bio string, portfolioURL *string) (*domain.User, error) {
	user, err := s.repo.GetByID(ctx, userID)
	if err != nil {
		return nil, err
	}
	user.Skills = skills
	user.Bio = bio
	if portfolioURL != nil {
		user.PortfolioURL = strings.TrimSpace(*portfolioURL)
	}

	if err := s.repo.UpdateProfile(ctx, user); err != nil {
		return nil, err
	}
	user.Password = ""
	return user, nil
}

func (s *UserService) UpdateAvatar(ctx context.Context, userID int64, avatarURL string) error {
	return s.repo.UpdateAvatar(ctx, userID, avatarURL)
}

func (s *UserService) ListUsers(ctx context.Context, skills []string) ([]*domain.User, error) {
	users, err := s.repo.List(ctx, skills)
	if err != nil {
		return nil, err
	}
	for _, u := range users {
		u.Password = ""
	}
	return users, nil
}
