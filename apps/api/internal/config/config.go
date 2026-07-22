package config

import (
	"net"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

type Config struct {
	Host             string
	Port             string
	DatabasePath     string
	ControlPort      int
	AdminGateway     bool
	PulseIntervalSec int
}

func Load() Config {
	return Config{
		Host:             envOrDefault("API_HOST", "127.0.0.1"),
		Port:             envOrDefault("API_PORT", "8080"),
		DatabasePath:     envOrDefault("DATABASE_PATH", "../../data/platform.db"),
		ControlPort:      envIntOrDefault("CONTROL_PORT", 3000),
		AdminGateway:     envBoolOrDefault("ADMIN_GATEWAY", false),
		PulseIntervalSec: envIntOrDefault("PULSE_INTERVAL_SEC", 45),
	}
}

func (c Config) Address() string {
	return net.JoinHostPort(c.Host, c.Port)
}

func (c Config) DataDir() string {
	return filepath.Dir(c.DatabasePath)
}

func envOrDefault(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}

func envIntOrDefault(key string, fallback int) int {
	raw := os.Getenv(key)
	if raw == "" {
		return fallback
	}
	n, err := strconv.Atoi(raw)
	if err != nil || n <= 0 || n > 65535 {
		return fallback
	}
	return n
}

func envBoolOrDefault(key string, fallback bool) bool {
	raw := strings.TrimSpace(strings.ToLower(os.Getenv(key)))
	if raw == "" {
		return fallback
	}
	switch raw {
	case "1", "true", "yes", "on":
		return true
	case "0", "false", "no", "off":
		return false
	default:
		return fallback
	}
}
