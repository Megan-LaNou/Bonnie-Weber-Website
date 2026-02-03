package config

import (
	"log/slog"
	"os"
)

type SiteConfig struct {
	Name           string
	URL            string
	DefaultOGImage string
}

type Config struct {
	Port string
	Env  string
	Site SiteConfig
}

func Load() *Config {
	cfg := &Config{
		Port: getEnvOrDefault("PORT", "3000"),
		Env:  getEnvOrDefault("ENV", "development"),
		Site: SiteConfig{
			Name:           getEnvOrDefault("SITE_NAME", "Bar BK Leatherworks"),
			URL:            getEnvOrDefault("SITE_URL", "http://localhost:3000"),
			DefaultOGImage: getEnvOrDefault("DEFAULT_OG_IMAGE", "/static/images/og-default.png"),
		},
	}

	slog.Debug("Configuration loaded",
		"port", cfg.Port,
		"env", cfg.Env,
		"site_name", cfg.Site.Name,
	)

	return cfg
}

func getEnvOrDefault(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
