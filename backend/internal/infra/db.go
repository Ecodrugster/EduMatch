package infra

import (
	"context"
	"fmt"
	"log"
	"strings"
	"time"

	"edumatch/config"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
)

func InitPostgres(cfg *config.Config) *pgxpool.Pool {
	var lastErr error
	const maxAttempts = 5

	for attempt := 1; attempt <= maxAttempts; attempt++ {
		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
		pool, err := pgxpool.New(ctx, cfg.PostgresDSN)
		if err == nil {
			if pingErr := pool.Ping(ctx); pingErr == nil {
				cancel()
				fmt.Println("✅ PostgreSQL connected")
				return pool
			} else {
				lastErr = pingErr
				pool.Close()
			}
		} else {
			lastErr = err
		}
		cancel()

		log.Printf("⏳ PostgreSQL connect attempt %d/%d failed (%v), retrying in 2s...", attempt, maxAttempts, lastErr)
		time.Sleep(2 * time.Second)
	}

	log.Fatalf("PostgreSQL ping failed after %d attempts: %v", maxAttempts, lastErr)
	return nil
}

func InitRedis(cfg *config.Config) *redis.Client {
	addr := strings.TrimSpace(cfg.RedisAddr)
	if addr == "" {
		log.Println("ℹ️ REDIS_ADDR not set; running without Redis.")
		return nil
	}

	rdb := redis.NewClient(&redis.Options{
		Addr:        addr,
		Password:    cfg.RedisPassword,
		DB:          0,
		MaxRetries:  1,
		DialTimeout: 2 * time.Second,
	})
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	if err := rdb.Ping(ctx).Err(); err != nil {
		_ = rdb.Close()
		log.Printf("⚠️ Warning: Unable to connect to Redis (%s): %v. Running without Redis.", addr, err)
		return nil
	}
	fmt.Println("✅ Redis connected")
	return rdb
}
