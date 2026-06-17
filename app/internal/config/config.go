package config

import (
	"os"
	"strconv"
	"time"
)

type Config struct {
	MasterDSN        string
	Slave1DSN        string
	Slave2DSN        string
	HTTPPort         string
	MaxOpenConns     int
	MaxIdleConns     int
	ConnMaxLifetime  time.Duration
}

func Load() Config {
	return Config{
		MasterDSN:       getEnv("MASTER_DSN", "postgres://appuser:apppass@localhost:5432/appdb?sslmode=disable"),
		Slave1DSN:       getEnv("SLAVE1_DSN", "postgres://appuser:apppass@localhost:5434/appdb?sslmode=disable"),
		Slave2DSN:       getEnv("SLAVE2_DSN", "postgres://appuser:apppass@localhost:5435/appdb?sslmode=disable"),
		HTTPPort:        getEnv("HTTP_PORT", "8080"),
		MaxOpenConns:    getEnvInt("DB_MAX_OPEN_CONNS", 25),
		MaxIdleConns:    getEnvInt("DB_MAX_IDLE_CONNS", 10),
		ConnMaxLifetime: getEnvDuration("DB_CONN_MAX_LIFETIME", 5*time.Minute),
	}
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func getEnvInt(key string, fallback int) int {
	if v := os.Getenv(key); v != "" {
		n, err := strconv.Atoi(v)
		if err == nil {
			return n
		}
	}
	return fallback
}

func getEnvDuration(key string, fallback time.Duration) time.Duration {
	if v := os.Getenv(key); v != "" {
		d, err := time.ParseDuration(v)
		if err == nil {
			return d
		}
	}
	return fallback
}
