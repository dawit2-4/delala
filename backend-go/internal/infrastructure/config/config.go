package config

import (
	"os"
	"strconv"
	"time"

	"github.com/joho/godotenv"
)

type DatabaseConfig struct {
	Host     string
	Port     string
	User     string
	Password string
	Name     string
	SSLMode  string
	PoolSize int
}

func (d DatabaseConfig) ConnectionString() string {
	return "host=" + d.Host + " port=" + d.Port + " user=" + d.User +
		" password=" + d.Password + " dbname=" + d.Name + " sslmode=" + d.SSLMode
}

type JWTConfig struct {
	Secret              string
	AccessTokenExpiry   time.Duration
	RefreshTokenExpiry  time.Duration
}

type CloudinaryConfig struct {
	CloudName string
	APIKey    string
	APISecret string
}

type ServerConfig struct {
	Host string
	Port int
}

type BrokerConfig struct {
	DefaultPhone     string
	DefaultWhatsApp  string
	DefaultFullName  string
}

type AdminConfig struct {
	Phone     string
	Password  string
	FullName  string
	Email     string
}

type AppConfig struct {
	Database    DatabaseConfig
	JWT         JWTConfig
	Cloudinary  CloudinaryConfig
	Server      ServerConfig
	Broker      BrokerConfig
	Admin       AdminConfig
	FrontendURL string
}

func Load() (*AppConfig, error) {
	_ = godotenv.Load()

	return &AppConfig{
		Database: DatabaseConfig{
			Host:     getEnv("DATABASE_HOST", "localhost"),
			Port:     getEnv("DATABASE_PORT", "5437"),
			User:     getEnv("DATABASE_USER", "delala_user"),
			Password: getEnv("DATABASE_PASSWORD", "delala_password"),
			Name:     getEnv("DATABASE_NAME", "delala"),
			SSLMode:  getEnv("DATABASE_SSL_MODE", "disable"),
			PoolSize: getEnvInt("DATABASE_POOL_SIZE", 10),
		},
		JWT: JWTConfig{
			Secret:             getEnv("JWT_SECRET", "your-super-secret-jwt-key-change-in-production"),
			AccessTokenExpiry:  time.Duration(getEnvInt("JWT_ACCESS_TOKEN_EXPIRY_MINUTES", 15)) * time.Minute,
			RefreshTokenExpiry: time.Duration(getEnvInt("JWT_REFRESH_TOKEN_EXPIRY_DAYS", 7)) * 24 * time.Hour,
		},
		Cloudinary: CloudinaryConfig{
			CloudName: getEnv("CLOUDINARY_CLOUD_NAME", ""),
			APIKey:    getEnv("CLOUDINARY_API_KEY", ""),
			APISecret: getEnv("CLOUDINARY_API_SECRET", ""),
		},
		Server: ServerConfig{
			Host: getEnv("SERVER_HOST", "0.0.0.0"),
			Port: getEnvInt("SERVER_PORT", 8080),
		},
		Broker: BrokerConfig{
			DefaultPhone:    getEnv("BROKER_DEFAULT_PHONE", ""),
			DefaultWhatsApp: getEnv("BROKER_DEFAULT_WHATSAPP", ""),
			DefaultFullName: getEnv("BROKER_DEFAULT_FULL_NAME", "Delala Support"),
		},
		Admin: AdminConfig{
			Phone:    getEnv("ADMIN_PHONE", ""),
			Password: getEnv("ADMIN_PASSWORD", ""),
			FullName: getEnv("ADMIN_FULL_NAME", "Super Admin"),
			Email:    getEnv("ADMIN_EMAIL", ""),
		},
		FrontendURL: getEnv("FRONTEND_URL", "http://localhost:3000"),
	}, nil
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func getEnvInt(key string, defaultValue int) int {
	if value := os.Getenv(key); value != "" {
		if intVal, err := strconv.Atoi(value); err == nil {
			return intVal
		}
	}
	return defaultValue
}

func getEnvBool(key string, defaultValue bool) bool {
	if value := os.Getenv(key); value != "" {
		return value == "true" || value == "1"
	}
	return defaultValue
}