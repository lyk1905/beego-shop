package config

import (
	"os"
	"strings"
	"time"

	"github.com/beego/beego/v2/server/web"
)

// Config holds runtime settings for the storefront, admin panel, and Directus integration.
type Config struct {
	AppName           string
	DataSource        string // "auto", "directus", or "demo"
	DirectusURL       string
	DirectusPublicURL string
	DirectusToken     string
	DirectusEmail     string
	DirectusPassword  string
	DirectusTimeout   time.Duration
	AdminUsername     string
	AdminPassword     string
}

// Load reads configuration from environment variables with fallback to Beego app.conf.
func Load() Config {
	cfg := Config{
		AppName:           getSetting("SHOP_APP_NAME", "appname", "南巷市集"),
		DataSource:        strings.ToLower(getSetting("SHOP_DATA_SOURCE", "shop_data_source", "auto")),
		DirectusURL:       strings.TrimRight(getSetting("DIRECTUS_URL", "directus_url", ""), "/"),
		DirectusPublicURL: strings.TrimRight(getSetting("DIRECTUS_PUBLIC_URL", "directus_public_url", ""), "/"),
		DirectusToken:     getSetting("DIRECTUS_TOKEN", "directus_token", ""),
		DirectusEmail:     getSetting("DIRECTUS_EMAIL", "directus_email", ""),
		DirectusPassword:  getSetting("DIRECTUS_PASSWORD", "directus_password", ""),
		DirectusTimeout:   10 * time.Second,
		AdminUsername:     getSetting("ADMIN_USERNAME", "admin_username", "admin"),
		AdminPassword:     getSetting("ADMIN_PASSWORD", "admin_password", "admin123"),
	}

	if cfg.DirectusPublicURL == "" {
		cfg.DirectusPublicURL = cfg.DirectusURL
	}

	if rawTimeout := getSetting("DIRECTUS_TIMEOUT", "directus_timeout", "10s"); rawTimeout != "" {
		if d, err := time.ParseDuration(rawTimeout); err == nil && d > 0 {
			cfg.DirectusTimeout = d
		}
	}

	if cfg.DataSource != "directus" && cfg.DataSource != "demo" {
		cfg.DataSource = "auto"
	}

	return cfg
}

func getSetting(envKey, confKey, fallback string) string {
	if v := strings.TrimSpace(os.Getenv(envKey)); v != "" {
		return v
	}
	if v, err := web.AppConfig.String(confKey); err == nil {
		if trimmed := strings.TrimSpace(v); trimmed != "" {
			return trimmed
		}
	}
	return fallback
}
