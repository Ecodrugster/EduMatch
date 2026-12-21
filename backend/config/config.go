package config

import (
	"log"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/joho/godotenv"
)

type MatchingConfig struct {
	WeightSkills        float64
	WeightTime          float64
	WeightReliability   float64
	UnverifiedFactor    float64
	NewbieReliability   float64
	MinScoreCutoff      int
	MaxActiveProjects   int
	TopCandidatesPerRole int
	TeamVariantsCount   int
	TeamAvgWeight       float64
	TeamMinWeight       float64
}

type TelegramConfig struct {
	BotToken                string
	BotUsername             string
	WebhookURL              string
	WebhookSecret           string
	PollingEnabled          bool
	LinkTTLMinutes          int
	ReminderIntervalMinutes int
	DeadlineReminderHours   int
	InviteReminderHours     int
	MaxRetryAttempts        int
	RetryBaseDelaySeconds   int
}

type Config struct {
	ServerPort            string
	AppPublicURL          string
	PostgresDSN           string
	RedisAddr             string
	RedisPassword         string
	JWTSecret             string
	RefreshSecret         string
	AccessTokenTTLMinutes int
	RefreshExpiryDays     int
	Matching              MatchingConfig
	Telegram              TelegramConfig
}

var AppConfig *Config

func DefaultMatchingConfig() MatchingConfig {
	return MatchingConfig{
		WeightSkills:         0.6,
		WeightTime:           0.2,
		WeightReliability:    0.2,
		UnverifiedFactor:     0.6,
		NewbieReliability:    0.6,
		MinScoreCutoff:       40,
		MaxActiveProjects:    2,
		TopCandidatesPerRole: 4,
		TeamVariantsCount:    3,
		TeamAvgWeight:        0.7,
		TeamMinWeight:        0.3,
	}
}

func DefaultTelegramConfig() TelegramConfig {
	return TelegramConfig{
		BotUsername:             "EduMatchNotifyBot",
		PollingEnabled:          true,
		LinkTTLMinutes:          15,
		ReminderIntervalMinutes: 15,
		DeadlineReminderHours:   48,
		InviteReminderHours:     24,
		MaxRetryAttempts:        3,
		RetryBaseDelaySeconds:   30,
	}
}

func Load() {
	// Load .env and .env.local files
	_ = godotenv.Load(".env.local", ".env", "../.env.local", "../.env")

	getEnv := func(key, fallback string) string {
		if value, exists := os.LookupEnv(key); exists {
			return value
		}
		return fallback
	}

	parseInt := func(key string, fallback int) int {
		str := getEnv(key, "")
		if str == "" {
			return fallback
		}
		v, err := strconv.Atoi(str)
		if err != nil {
			log.Printf("invalid int for %s: %v, using fallback %d", key, err, fallback)
			return fallback
		}
		return v
	}

	parseFloat := func(key string, fallback float64) float64 {
		str := getEnv(key, "")
		if str == "" {
			return fallback
		}
		v, err := strconv.ParseFloat(str, 64)
		if err != nil {
			log.Printf("invalid float for %s: %v, using fallback %f", key, err, fallback)
			return fallback
		}
		return v
	}

	parseBool := func(key string, fallback bool) bool {
		str := strings.ToLower(strings.TrimSpace(getEnv(key, "")))
		if str == "" {
			return fallback
		}
		return str == "true" || str == "1" || str == "yes"
	}

	postgresDSN := getEnv("DATABASE_URL", getEnv("POSTGRES_DSN", "postgres://postgres:postgres@localhost:5432/edumatch?sslmode=disable"))
	jwtSecret := getEnv("JWT_SECRET", "")
	if jwtSecret == "" {
		log.Println("WARNING: JWT_SECRET is not set in environment; using ephemeral development fallback")
		jwtSecret = "dev-only-jwt-secret-change-in-env"
	}
	refreshSecret := getEnv("REFRESH_SECRET", "")
	if refreshSecret == "" {
		log.Println("WARNING: REFRESH_SECRET is not set in environment; using ephemeral development fallback")
		refreshSecret = "dev-only-refresh-secret-change-in-env"
	}

	defMatch := DefaultMatchingConfig()
	defTg := DefaultTelegramConfig()

	webhookURL := strings.TrimSpace(getEnv("TELEGRAM_WEBHOOK_URL", ""))
	if webhookURL == "" {
		if renderURL := strings.TrimRight(strings.TrimSpace(getEnv("RENDER_EXTERNAL_URL", "")), "/"); renderURL != "" {
			webhookURL = renderURL + "/api/telegram/webhook"
		}
	}
	defaultPolling := defTg.PollingEnabled
	if webhookURL != "" {
		defaultPolling = false
	}

	defaultRedis := "localhost:6379"
	if os.Getenv("RENDER") != "" {
		defaultRedis = ""
	}

	cfg := &Config{
		ServerPort:            getEnv("PORT", getEnv("SERVER_PORT", "8080")),
		AppPublicURL:          strings.TrimRight(getEnv("APP_PUBLIC_URL", "http://localhost:5173"), "/"),
		PostgresDSN:           postgresDSN,
		RedisAddr:             getEnv("REDIS_ADDR", defaultRedis),
		RedisPassword:         getEnv("REDIS_PASSWORD", ""),
		JWTSecret:             jwtSecret,
		RefreshSecret:         refreshSecret,
		AccessTokenTTLMinutes: parseInt("ACCESS_TOKEN_TTL_MINUTES", 60),
		RefreshExpiryDays:     parseInt("REFRESH_EXPIRY_DAYS", 7),
		Matching: MatchingConfig{
			WeightSkills:         parseFloat("MATCH_WEIGHT_SKILLS", defMatch.WeightSkills),
			WeightTime:           parseFloat("MATCH_WEIGHT_TIME", defMatch.WeightTime),
			WeightReliability:    parseFloat("MATCH_WEIGHT_RELIABILITY", defMatch.WeightReliability),
			UnverifiedFactor:     parseFloat("MATCH_UNVERIFIED_FACTOR", defMatch.UnverifiedFactor),
			NewbieReliability:    parseFloat("MATCH_NEWBIE_RELIABILITY", defMatch.NewbieReliability),
			MinScoreCutoff:       parseInt("MATCH_MIN_SCORE_CUTOFF", defMatch.MinScoreCutoff),
			MaxActiveProjects:    parseInt("MATCH_MAX_ACTIVE_PROJECTS", defMatch.MaxActiveProjects),
			TopCandidatesPerRole: parseInt("MATCH_TOP_CANDIDATES", defMatch.TopCandidatesPerRole),
			TeamVariantsCount:    parseInt("MATCH_TEAM_VARIANTS", defMatch.TeamVariantsCount),
			TeamAvgWeight:        parseFloat("TEAM_AVG_WEIGHT", defMatch.TeamAvgWeight),
			TeamMinWeight:        parseFloat("TEAM_MIN_WEIGHT", defMatch.TeamMinWeight),
		},
		Telegram: TelegramConfig{
			BotToken:                strings.TrimSpace(getEnv("TELEGRAM_BOT_TOKEN", "")),
			BotUsername:             strings.TrimPrefix(strings.TrimSpace(getEnv("TELEGRAM_BOT_USERNAME", defTg.BotUsername)), "@"),
			WebhookURL:              webhookURL,
			WebhookSecret:           strings.TrimSpace(getEnv("TELEGRAM_WEBHOOK_SECRET", "")),
			PollingEnabled:          parseBool("TELEGRAM_POLLING_ENABLED", defaultPolling),
			LinkTTLMinutes:          parseInt("TELEGRAM_LINK_TTL_MINUTES", defTg.LinkTTLMinutes),
			ReminderIntervalMinutes: parseInt("TELEGRAM_REMINDER_INTERVAL_MINUTES", defTg.ReminderIntervalMinutes),
			DeadlineReminderHours:   parseInt("TELEGRAM_DEADLINE_REMINDER_HOURS", defTg.DeadlineReminderHours),
			InviteReminderHours:     parseInt("TELEGRAM_INVITE_REMINDER_HOURS", defTg.InviteReminderHours),
			MaxRetryAttempts:        parseInt("TELEGRAM_MAX_RETRY_ATTEMPTS", defTg.MaxRetryAttempts),
			RetryBaseDelaySeconds:   parseInt("TELEGRAM_RETRY_BASE_DELAY_SECONDS", defTg.RetryBaseDelaySeconds),
		},
	}
	AppConfig = cfg
}

func (c *Config) GetRedisOptions() *RedisOptions {
	return &RedisOptions{Addr: c.RedisAddr, Password: c.RedisPassword}
}

type RedisOptions struct {
	Addr     string
	Password string
}

func (c *Config) ServerAddress() string {
	return ":" + c.ServerPort
}

func (c *Config) AccessTokenExpiry() time.Duration {
	return time.Duration(c.AccessTokenTTLMinutes) * time.Minute
}

func (c *Config) RefreshTokenExpiry() time.Duration {
	return time.Duration(c.RefreshExpiryDays) * 24 * time.Hour
}
