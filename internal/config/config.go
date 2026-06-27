package config

import (
	"os"
	"strconv"
	"strings"
)

const (
	defaultListenAddr   = ":8080"
	defaultWorkspace    = "."
	defaultMaxChunkSize = int64(64 * 1024)
	defaultMaxBodySize  = int64(1 * 1024 * 1024)
	defaultRateLimit    = 120
)

func LoadFromEnv() Config {
	cfg := Config{
		ListenAddr:         envOrDefault("FILETOPROJECT_LISTEN_ADDR", defaultListenAddr),
		Workspace:          envOrDefault("FILETOPROJECT_WORKSPACE", defaultWorkspace),
		MaxChunkSize:       defaultMaxChunkSize,
		MaxRequestBodySize: defaultMaxBodySize,
		RateLimitPerMinute: defaultRateLimit,
	}

	if raw := strings.TrimSpace(os.Getenv("FILETOPROJECT_API_KEYS")); raw != "" {
		parts := strings.Split(raw, ",")
		cfg.APIKeys = make([]string, 0, len(parts))
		for _, part := range parts {
			k := strings.TrimSpace(part)
			if k != "" {
				cfg.APIKeys = append(cfg.APIKeys, k)
			}
		}
	}

	if raw := strings.TrimSpace(os.Getenv("FILETOPROJECT_MAX_CHUNK_SIZE")); raw != "" {
		if parsed, err := strconv.ParseInt(raw, 10, 64); err == nil && parsed > 0 {
			cfg.MaxChunkSize = parsed
		}
	}
	if raw := strings.TrimSpace(os.Getenv("FILETOPROJECT_MAX_REQUEST_BODY_SIZE")); raw != "" {
		if parsed, err := strconv.ParseInt(raw, 10, 64); err == nil && parsed > 0 {
			cfg.MaxRequestBodySize = parsed
		}
	}
	if raw := strings.TrimSpace(os.Getenv("FILETOPROJECT_RATE_LIMIT_PER_MINUTE")); raw != "" {
		if parsed, err := strconv.Atoi(raw); err == nil && parsed > 0 {
			cfg.RateLimitPerMinute = parsed
		}
	}

	return cfg
}

func envOrDefault(name, defaultValue string) string {
	value := strings.TrimSpace(os.Getenv(name))
	if value == "" {
		return defaultValue
	}
	return value
}
