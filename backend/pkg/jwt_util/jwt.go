package jwt_util

import (
	"time"

	"edumatch/config"
	"github.com/golang-jwt/jwt/v5"
)

type AccessClaims struct {
	UserID int64  `json:"user_id"`
	Role   string `json:"role,omitempty"`
	jwt.RegisteredClaims
}

type RefreshClaims struct {
	UserID int64  `json:"user_id"`
	Role   string `json:"role,omitempty"`
	jwt.RegisteredClaims
}

func GenerateAccessToken(cfg *config.Config, userID int64) (string, error) {
	return GenerateAccessTokenWithRole(cfg, userID, "student")
}

func GenerateAccessTokenWithRole(cfg *config.Config, userID int64, role string) (string, error) {
	if role == "" {
		role = "student"
	}
	ttl := time.Duration(cfg.AccessTokenTTLMinutes) * time.Minute
	now := time.Now()
	claims := AccessClaims{
		UserID: userID,
		Role:   role,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(now.Add(ttl)),
			IssuedAt:  jwt.NewNumericDate(now),
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(cfg.JWTSecret))
}

func GenerateRefreshToken(cfg *config.Config, userID int64) (string, error) {
	return GenerateRefreshTokenWithRole(cfg, userID, "student")
}

func GenerateRefreshTokenWithRole(cfg *config.Config, userID int64, role string) (string, error) {
	if role == "" {
		role = "student"
	}
	ttl := cfg.RefreshTokenExpiry()
	now := time.Now()
	claims := RefreshClaims{
		UserID: userID,
		Role:   role,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(now.Add(ttl)),
			IssuedAt:  jwt.NewNumericDate(now),
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(cfg.RefreshSecret))
}

func ValidateAccessToken(cfg *config.Config, tokenStr string) (int64, error) {
	uid, _, err := ValidateAccessTokenClaims(cfg, tokenStr)
	return uid, err
}

func ValidateAccessTokenClaims(cfg *config.Config, tokenStr string) (int64, string, error) {
	token, err := jwt.ParseWithClaims(tokenStr, &AccessClaims{}, func(t *jwt.Token) (any, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, jwt.ErrTokenSignatureInvalid
		}
		return []byte(cfg.JWTSecret), nil
	})
	if err != nil {
		return 0, "", err
	}
	if claims, ok := token.Claims.(*AccessClaims); ok && token.Valid {
		role := claims.Role
		if role == "" {
			role = "student"
		}
		return claims.UserID, role, nil
	}
	return 0, "", jwt.ErrTokenInvalidClaims
}

func ValidateRefreshToken(cfg *config.Config, tokenStr string) (int64, error) {
	uid, _, err := ValidateRefreshTokenClaims(cfg, tokenStr)
	return uid, err
}

func ValidateRefreshTokenClaims(cfg *config.Config, tokenStr string) (int64, string, error) {
	token, err := jwt.ParseWithClaims(tokenStr, &RefreshClaims{}, func(t *jwt.Token) (any, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, jwt.ErrTokenSignatureInvalid
		}
		return []byte(cfg.RefreshSecret), nil
	})
	if err != nil {
		return 0, "", err
	}
	if claims, ok := token.Claims.(*RefreshClaims); ok && token.Valid {
		role := claims.Role
		if role == "" {
			role = "student"
		}
		return claims.UserID, role, nil
	}
	return 0, "", jwt.ErrTokenInvalidClaims
}
