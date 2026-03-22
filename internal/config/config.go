package config

import (
	"os"
	"path/filepath"
	"strconv"
	"time"
)

type Config struct {
	Model        string
	OllamaHost   string
	Timeout      time.Duration
	SafetyMode   string
	AuditLogPath string
}

func Load() (Config, error) {
	home, _ := os.UserHomeDir()
	defaultAudit := filepath.Join(home, ".baish", "audit.log")

	cfg := Config{
		Model:        getEnv("BAISH_MODEL", "tinyllama"),
		OllamaHost:   getEnv("BAISH_OLLAMA_HOST", "http://127.0.0.1:11434"),
		Timeout:      time.Duration(getEnvInt("BAISH_TIMEOUT_MS", 2500)) * time.Millisecond,
		SafetyMode:   getEnv("BAISH_SAFETY_MODE", "strict"),
		AuditLogPath: getEnv("BAISH_AUDIT_LOG", defaultAudit),
	}

	return cfg, nil
}

func getEnv(key, fallback string) string {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}
	return value
}

func getEnvInt(key string, fallback int) int {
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
