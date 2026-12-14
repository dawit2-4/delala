package config

import (
	"os"
	"strconv"
	"time"
)

type Config struct {
	Server   ServerConfig
	Database DatabaseConfig
	JWT      JWTConfig
	Cloudinary CloudinaryConfig
	Broker   BrokerConfig
	Frontend FrontendConfig
	Admin    AdminConfig
}

type ServerConfig struct {
	Port     string
	GinMode  string
}

type DatabaseConfig struct {
	Host     string
	Port     string
	User     string
	Password string
	Name     string
	SSLMode  string
}

type JWTConfig struct {
	Secret            string
	ExpiryHours       int
	RefreshExpiryHours int
}

type CloudinaryConfig struct {
	CloudName string
	APIKey    string
	APISecret string
}

type BrokerConfig struct {
	Phone     string
	WhatsApp  string
	FullName  string
}

type FrontendConfig struct {
	URL string
}

type AdminConfig struct {
	Phone     string
	Password  string
	FullName  string
	Email     string
}

func Load() *Config {
	return &Config{
		Server: ServerConfig{
			Port:    getEnv("SERVER_PORT", "8080"),
			GinMode: getEnv("GIN_MODE", "debug"),
		},
		Database: DatabaseConfig{
			Host:     getEnv("DB_HOST", "localhost"),
			Port:     getEnv("DB_PORT", "5432"),
			User:     getEnv("DB_USER", "postgres"),
			Password: getEnv("DB_PASSWORD", "postgres"),
			Name:     getEnv("DB_NAME", "delala"),
			SSLMode:  getEnv("DB_SSLMODE", "disable"),
		},
		JWT: JWTConfig{
			Secret:            getEnv("JWT_SECRET", "your-super-secret-jwt-key-change-in-production-min-32-chars"),
			ExpiryHours:       getEnvAsInt("JWT_EXPIRY_HOURS", 24),
			RefreshExpiryHours: getEnvAsInt("JWT_REFRESH_EXPIRY_HOURS", 168),
		},
		Cloudinary: CloudinaryConfig{
			CloudName: getEnv("CLOUDINARY_CLOUD_NAME", ""),
			APIKey:    getEnv("CLOUDINARY_API_KEY", ""),
			APISecret: getEnv("CLOUDINARY_API_SECRET", ""),
		},
		Broker: BrokerConfig{
			Phone:    getEnv("BROKER_PHONE", "+251911000111"),
			WhatsApp: getEnv("BROKER_WHATSAPP", "251911000111"),
			FullName: getEnv("BROKER_FULL_NAME", "Ato Samuel (Delala)"),
		},
		Frontend: FrontendConfig{
			URL: getEnv("FRONTEND_URL", "http://localhost:3000"),
		},
		Admin: AdminConfig{
			Phone:    getEnv("ADMIN_PHONE", "+251911000111"),
			Password: getEnv("ADMIN_PASSWORD", "securepassword123"),
			FullName: getEnv("ADMIN_FULL_NAME", "Ato Samuel (Delala)"),
			Email:    getEnv("ADMIN_EMAIL", "admin@delala.et"),
		},
	}
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func getEnvAsInt(key string, defaultValue int) int {
	if value := os.Getenv(key); value != "" {
		if intVal, err := strconv.Atoi(value); err == nil {
			return intVal
		}
	}
	return defaultValue
}

func (c *Config) GetDSN() string {
	return "host=" + c.Database.Host +
		" port=" + c.Database.Port +
		" user=" + c.Database.User +
		" password=" + c.Database.Password +
		" dbname=" + c.Database.Name +
		" sslmode=" + c.Database.SSLMode
}

func (c *Config) GetJWTExpiry() time.Duration {
	return time.Duration(c.JWT.ExpiryHours) * time.Hour
}

func (c *Config) GetJWTRefreshExpiry() time.Duration {
	return time.Duration(c.JWT.RefreshExpiryHours) * time.Hour
}