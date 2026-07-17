package config

import (
	"net"
	"os"
)

type Config struct {
	Host         string
	Port         string
	DatabasePath string
}

func Load() Config {
	return Config{
		Host:         envOrDefault("API_HOST", "127.0.0.1"),
		Port:         envOrDefault("API_PORT", "8080"),
		DatabasePath: envOrDefault("DATABASE_PATH", "../../data/platform.db"),
	}
}

func (c Config) Address() string {
	return net.JoinHostPort(c.Host, c.Port)
}

func envOrDefault(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
