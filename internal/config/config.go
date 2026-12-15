// Package config reads the service's settings from the environment, loading a
// .env file first when one is present. Real environment variables win over the
// file, so a deployment can override anything without editing it.
package config

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

type Config struct {
	Addr             string
	Production       bool
	DatabaseURL      string
	PoolMax          int32
	StatementTimeout time.Duration
	SessionSecret    string
	SessionTTL       time.Duration
	PublicAPIToken   string
	MediaDir         string
	MediaPublicPath  string
	MediaMaxBytes    int64
	DevBypassAuth    bool
	// CORSOrigins are the browser origins allowed to call the API directly with
	// the session cookie (the dashboard). Exact match, no wildcards.
	CORSOrigins []string
	// TrustedProxies are the addresses (or CIDRs) of reverse proxies / load
	// balancers in front of this service; only they may set X-Forwarded-For.
	TrustedProxies []string
}

// loadEnvFile reads environment variables from a .env file if it exists.
// Parses KEY=VALUE pairs, supports quoted values with single or double quotes.
// Only sets environment variables that are not already set (actual env vars take precedence).
// Silently ignores file not found, comments (lines starting with #), and empty lines.
func loadEnvFile(path string) {
	f, err := os.Open(path)
	if err != nil {
		return
	}
	defer f.Close()

	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		key, value, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		key = strings.TrimSpace(key)
		value = strings.TrimSpace(value)
		if len(value) >= 2 && (value[0] == '"' || value[0] == '\'') && value[len(value)-1] == value[0] {
			value = value[1 : len(value)-1]
		}
		if _, set := os.LookupEnv(key); !set {
			os.Setenv(key, value)
		}
	}
}

// intEnv parses an environment variable as a 64-bit integer.
// Returns fallback value if variable is not set, is not a valid integer, or is not positive.
// Used to parse database pool size, timeouts, and other numeric configuration.
func intEnv(key string, fallback int64) int64 {
	if v, err := strconv.ParseInt(strings.TrimSpace(os.Getenv(key)), 10, 64); err == nil && v > 0 {
		return v
	}
	return fallback
}

// Load builds the configuration and refuses to start when something the
// service cannot run safely without is missing.
// Load reads configuration from environment variables and .env file.
// Loads .env file first (if present), then applies environment variables which take precedence.
// Validates required fields (DATABASE_URL, CMS_SESSION_SECRET must be at least 32 chars).
// Returns error if required configuration is missing.
// Sets reasonable defaults: address=127.0.0.1:8080, media dir="../cms-website/public/uploads".
func Load() (*Config, error) {
	loadEnvFile(".env")

	c := &Config{
		Addr:             strings.TrimSpace(os.Getenv("CMS_BACKEND_ADDR")),
		Production:       strings.EqualFold(os.Getenv("APP_ENV"), "production"),
		DatabaseURL:      strings.TrimSpace(os.Getenv("DATABASE_URL")),
		PoolMax:          int32(intEnv("DATABASE_POOL_MAX", 10)),
		StatementTimeout: time.Duration(intEnv("DATABASE_STATEMENT_TIMEOUT_MS", 8000)) * time.Millisecond,
		SessionSecret:    strings.TrimSpace(os.Getenv("CMS_SESSION_SECRET")),
		SessionTTL:       time.Duration(intEnv("CMS_SESSION_TTL_HOURS", 12)) * time.Hour,
		PublicAPIToken:   strings.TrimSpace(os.Getenv("CMS_PUBLIC_API_TOKEN")),
		MediaDir:         strings.TrimSpace(os.Getenv("CMS_MEDIA_DIR")),
		MediaPublicPath:  strings.TrimRight(strings.TrimSpace(os.Getenv("CMS_MEDIA_PUBLIC_PATH")), "/"),
		MediaMaxBytes:    intEnv("CMS_MEDIA_MAX_BYTES", 5*1024*1024),
	}

	for _, o := range strings.Split(os.Getenv("CMS_CORS_ORIGINS"), ",") {
		if o = strings.TrimRight(strings.TrimSpace(o), "/"); o != "" {
			c.CORSOrigins = append(c.CORSOrigins, o)
		}
	}
	for _, p := range strings.Split(os.Getenv("CMS_TRUSTED_PROXIES"), ",") {
		if p = strings.TrimSpace(p); p != "" {
			c.TrustedProxies = append(c.TrustedProxies, p)
		}
	}
	if len(c.CORSOrigins) == 0 && !c.Production {
		// Local development: the dashboard runs on port 3001.
		c.CORSOrigins = []string{"http://localhost:3001", "http://127.0.0.1:3001"}
	}

	if c.Addr == "" {
		// Loopback by default: the Next.js server is the only intended caller.
		c.Addr = "127.0.0.1:8080"
	}
	if c.MediaDir == "" {
		// c.MediaDir = "../cms-website/public/uploads"
		c.MediaDir = "../corporate-web-rev/public/uploads"
	}
	if c.MediaPublicPath == "" {
		c.MediaPublicPath = "/uploads"
	}
	// A production process ignores the bypass whatever the variable says.
	c.DevBypassAuth = !c.Production && os.Getenv("CMS_DEV_BYPASS_AUTH") == "true"

	var missing []string
	if c.DatabaseURL == "" {
		missing = append(missing, "DATABASE_URL")
	}
	if len(c.SessionSecret) < 32 {
		missing = append(missing, "CMS_SESSION_SECRET (at least 32 characters)")
	}
	if len(missing) > 0 {
		return nil, fmt.Errorf("missing configuration: %s", strings.Join(missing, ", "))
	}
	return c, nil
}
