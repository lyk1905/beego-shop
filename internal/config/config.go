package config

import (
	"errors"
	"fmt"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/beego/beego/v2/server/web"
	"golang.org/x/crypto/bcrypt"
)

const (
	// MinSessionSecretLength enforces strong entropy for session/CSRF secrets in production.
	MinSessionSecretLength = 32
	// MinProdPasswordLength enforces strong plaintext admin passwords when bcrypt hash is not used.
	MinProdPasswordLength = 12
)

var weakPasswords = map[string]struct{}{
	"admin":       {},
	"admin123":    {},
	"admin1234":   {},
	"admin123456": {},
	"password":    {},
	"password123": {},
	"123456":      {},
	"12345678":    {},
	"1234567890":  {},
	"root":        {},
	"root123":     {},
	"qwerty":      {},
	"test":        {},
	"test1234":    {},
	"demo":        {},
	"demo1234":    {},
}

// Config holds runtime settings for the storefront, admin panel, security, and Directus integration.
type Config struct {
	AppName            string
	RunMode            string // "prod" or "dev"
	DataSource         string // "directus" or "memory"
	DirectusURL        string
	DirectusPublicURL  string
	DirectusToken      string
	DirectusEmail      string
	DirectusPassword   string
	DirectusTimeout    time.Duration
	AdminUsername      string
	AdminPassword      string
	AdminPasswordHash  string
	SessionSecret      string
	CookieSecure       bool
	LoginRateMax       int
	LoginRateWindow    time.Duration
}

// Load reads configuration from environment variables with fallback to Beego app.conf.
func Load() Config {
	runMode := strings.ToLower(getSetting("BEEGO_RUNMODE", "runmode", "prod"))
	if runMode != "dev" && runMode != "prod" {
		runMode = "prod"
	}

	dataSource := strings.ToLower(getSetting("SHOP_DATA_SOURCE", "shop_data_source", "directus"))

	cfg := Config{
		AppName:           getSetting("SHOP_APP_NAME", "appname", "南巷市集"),
		RunMode:           runMode,
		DataSource:        dataSource,
		DirectusURL:       strings.TrimRight(getSetting("DIRECTUS_URL", "directus_url", ""), "/"),
		DirectusPublicURL: strings.TrimRight(getSetting("DIRECTUS_PUBLIC_URL", "directus_public_url", ""), "/"),
		DirectusToken:     getSetting("DIRECTUS_TOKEN", "directus_token", ""),
		DirectusEmail:     getSetting("DIRECTUS_EMAIL", "directus_email", ""),
		DirectusPassword:  getSetting("DIRECTUS_PASSWORD", "directus_password", ""),
		DirectusTimeout:   10 * time.Second,
		AdminUsername:     getSetting("ADMIN_USERNAME", "admin_username", ""),
		AdminPassword:     getSetting("ADMIN_PASSWORD", "admin_password", ""),
		AdminPasswordHash: getSetting("ADMIN_PASSWORD_HASH", "admin_password_hash", ""),
		SessionSecret:     getSetting("SESSION_SECRET", "session_secret", ""),
		CookieSecure:      parseBool(getSetting("SESSION_COOKIE_SECURE", "session_cookie_secure", "false")),
		LoginRateMax:      5,
		LoginRateWindow:   15 * time.Minute,
	}

	if cfg.DirectusPublicURL == "" {
		cfg.DirectusPublicURL = cfg.DirectusURL
	}

	if rawTimeout := getSetting("DIRECTUS_TIMEOUT", "directus_timeout", "10s"); rawTimeout != "" {
		if d, err := time.ParseDuration(rawTimeout); err == nil && d > 0 {
			cfg.DirectusTimeout = d
		}
	}

	if rawMax := getSetting("ADMIN_LOGIN_RATE_LIMIT", "admin_login_rate_limit", "5"); rawMax != "" {
		if n, err := strconv.Atoi(rawMax); err == nil && n > 0 {
			cfg.LoginRateMax = n
		}
	}
	if rawWin := getSetting("ADMIN_LOGIN_RATE_WINDOW", "admin_login_rate_window", "15m"); rawWin != "" {
		if d, err := time.ParseDuration(rawWin); err == nil && d > 0 {
			cfg.LoginRateWindow = d
		}
	}

	return cfg
}

// Validate enforces required production credentials, backend connectivity settings, and secret strength.
func (c Config) Validate() error {
	var errs []string

	switch c.DataSource {
	case "directus":
		if c.DirectusURL == "" {
			errs = append(errs, "缺少 DIRECTUS_URL：生产环境必须配置 Directus 服务地址")
		} else if u, err := url.Parse(c.DirectusURL); err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
			errs = append(errs, fmt.Sprintf("DIRECTUS_URL 格式无效 (%q)：必须为合法的 http/https 地址", c.DirectusURL))
		}
		if c.DirectusToken == "" && (c.DirectusEmail == "" || c.DirectusPassword == "") {
			errs = append(errs, "缺少 Directus 鉴权配置：请配置 DIRECTUS_TOKEN，或同时配置 DIRECTUS_EMAIL 与 DIRECTUS_PASSWORD")
		}
	case "memory":
		if c.IsProd() {
			errs = append(errs, "生产模式 (BEEGO_RUNMODE=prod) 禁止使用 SHOP_DATA_SOURCE=memory，请配置 Directus 持久化后端")
		}
	default:
		errs = append(errs, fmt.Sprintf("不支持的 SHOP_DATA_SOURCE=%q（仅支持 directus 或本地开发 memory）", c.DataSource))
	}

	if strings.TrimSpace(c.AdminUsername) == "" {
		errs = append(errs, "缺少 ADMIN_USERNAME：必须显式配置管理员账号")
	}

	if c.AdminPasswordHash != "" {
		if _, err := bcrypt.Cost([]byte(c.AdminPasswordHash)); err != nil {
			errs = append(errs, "ADMIN_PASSWORD_HASH 不是有效的 bcrypt 哈希值")
		}
	} else if c.AdminPassword == "" {
		errs = append(errs, "缺少管理员密码：请配置 ADMIN_PASSWORD_HASH（推荐 bcrypt）或 ADMIN_PASSWORD")
	} else {
		if _, isWeak := weakPasswords[strings.ToLower(strings.TrimSpace(c.AdminPassword))]; isWeak {
			errs = append(errs, "ADMIN_PASSWORD 过于简单，请使用高强度密码或 ADMIN_PASSWORD_HASH")
		}
		if c.IsProd() && len(c.AdminPassword) < MinProdPasswordLength {
			errs = append(errs, fmt.Sprintf("生产模式下 ADMIN_PASSWORD 长度不能少于 %d 位（推荐使用 ADMIN_PASSWORD_HASH）", MinProdPasswordLength))
		}
	}

	if c.IsProd() {
		if len(c.SessionSecret) < MinSessionSecretLength {
			errs = append(errs, fmt.Sprintf("生产模式必须配置长度不少于 %d 字符的 SESSION_SECRET", MinSessionSecretLength))
		}
	}

	if len(errs) > 0 {
		return errors.New("启动配置校验失败：\n  - " + strings.Join(errs, "\n  - "))
	}
	return nil
}

// IsProd returns true when running in production mode.
func (c Config) IsProd() bool {
	return c.RunMode != "dev"
}

func getSetting(envKey, confKey, fallback string) string {
	if v := strings.TrimSpace(os.Getenv(envKey)); v != "" {
		return v
	}
	if web.AppConfig != nil {
		if v, err := web.AppConfig.String(confKey); err == nil {
			if trimmed := strings.TrimSpace(v); trimmed != "" {
				return trimmed
			}
		}
	}
	return fallback
}

func parseBool(raw string) bool {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "1", "true", "yes", "on":
		return true
	default:
		return false
	}
}
