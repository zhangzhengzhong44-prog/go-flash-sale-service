package config

import (
	"os"
	"strconv"
	"time"
)

type Config struct {
	Addr           string
	MySQLDSN       string
	RedisAddr      string
	RedisPassword  string
	RedisDB        int
	StreamName     string
	ConsumerGroup  string
	ConsumerName   string
	WorkerInterval time.Duration
}

func Load() Config {
	return Config{
		Addr:           env("APP_ADDR", ":8080"),
		MySQLDSN:       env("MYSQL_DSN", "root:root@tcp(127.0.0.1:3306)/coupon_seckill?parseTime=true&multiStatements=true"),
		RedisAddr:      env("REDIS_ADDR", "127.0.0.1:6379"),
		RedisPassword:  env("REDIS_PASSWORD", ""),
		RedisDB:        envInt("REDIS_DB", 0),
		StreamName:     env("STREAM_NAME", "coupon:orders"),
		ConsumerGroup:  env("CONSUMER_GROUP", "order-workers"),
		ConsumerName:   env("CONSUMER_NAME", "worker-1"),
		WorkerInterval: time.Second,
	}
}

func env(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}

func envInt(key string, fallback int) int {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}
	parsed, err := strconv.Atoi(value)
	if err != nil {
		return fallback
	}
	return parsed
}
