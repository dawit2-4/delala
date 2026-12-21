package config

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/joho/godotenv"
	"github.com/rs/zerolog/log"
)

type DatabaseConfig struct {
	// URL is the optional DATABASE_URL connection string
	// (postgres://user:pass@host:port/dbname?sslmode=...). When set it
	// takes precedence over the discrete fields below, which remain the
	// local/Docker Compose configuration path. Managed hosts such as
	// Render provide DATABASE_URL directly.
	URL      string
	Host     string
	Port     string
	User     string
	Password string
	Name     string
	SSLMode  string
	PoolSize int
}

func (d DatabaseConfig) ConnectionString() string {
	if d.URL != "" {
		return d.urlWithSSLMode()
	}
	// Quote values so passwords containing spaces or quotes cannot break or
	// inject connection parameters.
	quote := func(v string) string {
		return "'" + strings.ReplaceAll(strings.ReplaceAll(v, `\`, `\\`), `'`, `\'`) + "'"
	}
	return "host=" + quote(d.Host) + " port=" + quote(d.Port) + " user=" + quote(d.User) +
		" password=" + quote(d.Password) + " dbname=" + quote(d.Name) + " sslmode=" + quote(d.SSLMode)
}

// urlWithSSLMode returns DATABASE_URL unchanged, except that an explicitly
// configured DATABASE_SSL_MODE is added as the sslmode query parameter when
// the URL does not already specify one. A sslmode inside the URL always
// wins. Unparseable URLs are returned as-is; validate() rejects them.
func (d DatabaseConfig) urlWithSSLMode() string {
	if d.SSLMode == "" {
		return d.URL
	}
	u, err := url.Parse(d.URL)
	if err != nil {
		return d.URL
	}
	q := u.Query()
	if q.Get("sslmode") != "" {
		return d.URL
	}
	q.Set("sslmode", d.SSLMode)
	u.RawQuery = q.Encode()
	return u.String()
}

// validateDatabaseURL checks that DATABASE_URL is a postgres URL with a
// host and database name. It never includes the URL (which contains the
// password) in error messages.
func validateDatabaseURL(raw string) error {
	u, err := url.Parse(raw)
	if err != nil || (u.Scheme != "postgres" && u.Scheme != "postgresql") {
		return fmt.Errorf("DATABASE_URL must be a postgres:// or postgresql:// connection string")
	}
	if u.Host == "" || strings.Trim(u.Path, "/") == "" {
		return fmt.Errorf("DATABASE_URL must include a host and database name")
	}
	return nil
}

type JWTConfig struct {
	Secret             string
	AccessTokenExpiry  time.Duration
	RefreshTokenExpiry time.Duration
}

type CloudinaryConfig struct {
	CloudName string
	APIKey    string
	APISecret string
}

func (c CloudinaryConfig) Configured() bool {
	return c.CloudName != "" && c.APIKey != "" && c.APISecret != ""
}

type SMTPConfig struct {
	Host string
	Port int
	User string
	Pass string
	From string
}

func (s SMTPConfig) Configured() bool {
	return s.Host != "" && s.From != ""
}

type ServerConfig struct {
	Host string
	Port int
}

type BrokerConfig struct {
	DefaultPhone    string
	DefaultWhatsApp string
	DefaultFullName string
}

// GoogleConfig holds "Login with Google" OAuth settings. The feature is
// enabled only when both ClientID and ClientSecret are set.
type GoogleConfig struct {
	ClientID     string
	ClientSecret string
	RedirectURL  string
}

func (g GoogleConfig) Configured() bool {
	return g.ClientID != "" && g.ClientSecret != ""
}

type AdminConfig struct {
	Phone    string
	Password string
	FullName string
	Email    string
}

type AppConfig struct {
	AppEnv        string // "development" | "production" | "test"
	Database      DatabaseConfig
	JWT           JWTConfig
	Cloudinary    CloudinaryConfig
	SMTP          SMTPConfig
	Server        ServerConfig
	Broker        BrokerConfig
	Admin         AdminConfig
	Google        GoogleConfig
	FrontendURL   string   // raw FRONTEND_URL value
	CORSOrigins   []string // parsed FRONTEND_URL (comma-separated)
	UploadDir     string
	PublicBaseURL string // optional; makes uploaded-file URLs absolute
	// SeedDemoData (SEED_DEMO_DATA=true) creates demo brokers/listings on
	// startup. Off by default and always refused in production.
	SeedDemoData bool
}

func (c *AppConfig) IsProduction() bool { return c.AppEnv == "production" }
func (c *AppConfig) IsDevelopment() bool {
	return c.AppEnv == "development" || c.AppEnv == "dev" || c.AppEnv == "test"
}

// placeholderSecrets are values that must never be used as real secrets.
func looksLikePlaceholder(secret string) bool {
	lower := strings.ToLower(secret)
	for _, marker := range []string{
		"change-me", "changeme", "change_me", "example", "placeholder",
		"your-secret", "your_secret", "dev-secret", "development-secret",
		"default-secret", "secret123", "password123",
	} {
		if strings.Contains(lower, marker) {
			return true
		}
	}
	return false
}

func Load() (*AppConfig, error) {
	_ = godotenv.Load()

	appEnv := strings.ToLower(getEnv("APP_ENV", "development"))

	// DATABASE_URL (managed hosts such as Render) takes precedence over
	// the discrete DATABASE_* fields (local/Docker Compose). The SSL mode
	// defaults to "disable" only for the discrete path; with DATABASE_URL
	// an unset DATABASE_SSL_MODE leaves the URL's own sslmode untouched.
	databaseURL := strings.TrimSpace(os.Getenv("DATABASE_URL"))
	sslMode := os.Getenv("DATABASE_SSL_MODE")
	if sslMode == "" && databaseURL == "" {
		sslMode = "disable"
	}

	cfg := &AppConfig{
		AppEnv: appEnv,
		Database: DatabaseConfig{
			URL:      databaseURL,
			Host:     getEnv("DATABASE_HOST", "localhost"),
			Port:     getEnv("DATABASE_PORT", "5437"),
			User:     getEnv("DATABASE_USER", "delala_user"),
			Password: getEnv("DATABASE_PASSWORD", ""),
			Name:     getEnv("DATABASE_NAME", "delala"),
			SSLMode:  sslMode,
			PoolSize: getEnvInt("DATABASE_POOL_SIZE", 10),
		},
		JWT: JWTConfig{
			Secret:             getEnv("JWT_SECRET", ""),
			AccessTokenExpiry:  time.Duration(getEnvInt("JWT_ACCESS_TOKEN_EXPIRY_MINUTES", 15)) * time.Minute,
			RefreshTokenExpiry: time.Duration(getEnvInt("JWT_REFRESH_TOKEN_EXPIRY_DAYS", 7)) * 24 * time.Hour,
		},
		Cloudinary: CloudinaryConfig{
			CloudName: getEnv("CLOUDINARY_CLOUD_NAME", ""),
			APIKey:    getEnv("CLOUDINARY_API_KEY", ""),
			APISecret: getEnv("CLOUDINARY_API_SECRET", ""),
		},
		SMTP: SMTPConfig{
			Host: getEnv("SMTP_HOST", ""),
			Port: getEnvInt("SMTP_PORT", 587),
			User: getEnv("SMTP_USER", ""),
			Pass: getEnv("SMTP_PASS", ""),
			From: getEnv("SMTP_FROM", ""),
		},
		Server: ServerConfig{
			Host: getEnv("SERVER_HOST", "0.0.0.0"),
			// PORT (injected by managed hosts such as Render, which
			// expect the service to bind it) takes precedence over
			// SERVER_PORT (local/Docker Compose).
			Port: getEnvInt("PORT", getEnvInt("SERVER_PORT", 8080)),
		},
		Broker: BrokerConfig{
			DefaultPhone:    getEnv("BROKER_DEFAULT_PHONE", ""),
			DefaultWhatsApp: getEnv("BROKER_DEFAULT_WHATSAPP", ""),
			DefaultFullName: getEnv("BROKER_DEFAULT_FULL_NAME", "EpraHouses Support"),
		},
		Admin: AdminConfig{
			Phone:    getEnv("ADMIN_PHONE", ""),
			Password: getEnv("ADMIN_PASSWORD", ""),
			FullName: getEnv("ADMIN_FULL_NAME", "Super Admin"),
			Email:    getEnv("ADMIN_EMAIL", ""),
		},
		Google: GoogleConfig{
			ClientID:     getEnv("GOOGLE_CLIENT_ID", ""),
			ClientSecret: getEnv("GOOGLE_CLIENT_SECRET", ""),
			RedirectURL:  getEnv("GOOGLE_REDIRECT_URL", "http://localhost:8080/api/v1/auth/google/callback"),
		},
		FrontendURL:   getEnv("FRONTEND_URL", "http://localhost:3000"),
		UploadDir:     getEnv("UPLOAD_DIR", "uploads"),
		PublicBaseURL: strings.TrimRight(getEnv("PUBLIC_BASE_URL", ""), "/"),
		SeedDemoData:  getEnvBool("SEED_DEMO_DATA", false),
	}

	for _, origin := range strings.Split(cfg.FrontendURL, ",") {
		if origin = strings.TrimSpace(origin); origin != "" {
			cfg.CORSOrigins = append(cfg.CORSOrigins, strings.TrimRight(origin, "/"))
		}
	}
	if cfg.IsDevelopment() {
		for _, dev := range []string{
			"http://localhost:3000", "http://localhost:3001",
			"http://127.0.0.1:3000", "http://127.0.0.1:3001",
		} {
			found := false
			for _, o := range cfg.CORSOrigins {
				if o == dev {
					found = true
				}
			}
			if !found {
				cfg.CORSOrigins = append(cfg.CORSOrigins, dev)
			}
		}
	}

	if err := cfg.validate(); err != nil {
		return nil, err
	}
	return cfg, nil
}

func (c *AppConfig) validate() error {
	if c.JWT.AccessTokenExpiry <= 0 || c.JWT.RefreshTokenExpiry <= 0 {
		return fmt.Errorf("JWT token expiry values must be positive")
	}
	if c.Database.PoolSize < 1 || c.Database.PoolSize > 100 {
		return fmt.Errorf("DATABASE_POOL_SIZE must be between 1 and 100")
	}
	if c.Server.Port < 1 || c.Server.Port > 65535 {
		return fmt.Errorf("PORT/SERVER_PORT must be between 1 and 65535")
	}
	if c.Database.URL != "" {
		if err := validateDatabaseURL(c.Database.URL); err != nil {
			return err
		}
	}

	if c.IsProduction() {
		if len(c.JWT.Secret) < 32 || looksLikePlaceholder(c.JWT.Secret) {
			return fmt.Errorf("JWT_SECRET must be set to a strong random value of at least 32 characters in production")
		}
		if c.Database.URL == "" && c.Database.Password == "" {
			return fmt.Errorf("DATABASE_URL or DATABASE_PASSWORD must be set in production")
		}
		if len(c.CORSOrigins) == 0 {
			return fmt.Errorf("FRONTEND_URL must be set in production (used for CORS)")
		}
		for _, origin := range c.CORSOrigins {
			if origin == "*" {
				return fmt.Errorf("FRONTEND_URL must not be * in production")
			}
		}
		if !c.SMTP.Configured() {
			log.Warn().Msg("SMTP is not configured: verification/reset emails will fail in production")
		}
		return nil
	}

	// Development: never fall back to a known/default secret. Generate an
	// ephemeral one so local runs work without committing secrets; tokens
	// simply stop validating across restarts.
	if c.JWT.Secret == "" || looksLikePlaceholder(c.JWT.Secret) {
		buf := make([]byte, 32)
		if _, err := rand.Read(buf); err != nil {
			return fmt.Errorf("failed to generate ephemeral JWT secret: %w", err)
		}
		c.JWT.Secret = hex.EncodeToString(buf)
		log.Warn().Msg("JWT_SECRET not set (or placeholder): using an ephemeral development secret; set JWT_SECRET in .env for stable tokens")
	} else if len(c.JWT.Secret) < 16 {
		log.Warn().Msg("JWT_SECRET is short (<16 chars); use at least 32 random characters outside local development")
	}
	return nil
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func getEnvBool(key string, defaultValue bool) bool {
	if value := os.Getenv(key); value != "" {
		if boolVal, err := strconv.ParseBool(strings.TrimSpace(value)); err == nil {
			return boolVal
		}
		log.Warn().Str("key", key).Msg("Ignoring non-boolean environment value")
	}
	return defaultValue
}

func getEnvInt(key string, defaultValue int) int {
	if value := os.Getenv(key); value != "" {
		if intVal, err := strconv.Atoi(value); err == nil {
			return intVal
		}
		log.Warn().Str("key", key).Msg("Ignoring non-integer environment value")
	}
	return defaultValue
}
