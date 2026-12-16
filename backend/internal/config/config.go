package config

import (
	"os"
	"strconv"
	"strings"
)

type Config struct {
	Port        string
	DataDir     string
	WebDir      string
	PublicURL   string
	APIToken    string
	MaxUploadMB int
}

func Load() Config {
	port := envOrDefault("PORT", "8080")
	dataDir := envOrDefault("DATA_DIR", "./data")
	webDir := envOrDefault("WEB_DIR", "../frontend/dist")
	publicURL := strings.TrimRight(os.Getenv("PUBLIC_URL"), "/")
	apiToken := os.Getenv("API_TOKEN")

	maxUploadMB := 512
	if raw := os.Getenv("MAX_UPLOAD_MB"); raw != "" {
		if parsed, err := strconv.Atoi(raw); err == nil && parsed > 0 {
			maxUploadMB = parsed
		}
	}

	return Config{
		Port:        port,
		DataDir:     dataDir,
		WebDir:      webDir,
		PublicURL:   publicURL,
		APIToken:    apiToken,
		MaxUploadMB: maxUploadMB,
	}
}

func envOrDefault(key, fallback string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		return v
	}
	return fallback
}
