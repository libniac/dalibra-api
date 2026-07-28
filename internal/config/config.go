package config

import (
	"fmt"
	"log/slog"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/joho/godotenv"
)

const (
	defaultJWTSecret     = "dalibra-local-jwt-secret-change-in-production-2026"
	defaultAdminPassword = "Dalibra2026!"
)

type Config struct {
	App      AppConfig
	Server   ServerConfig
	Database DatabaseConfig
	Auth     AuthConfig
	Storage  StorageConfig
	CORS     CORSConfig
}

type AppConfig struct {
	Environment string
	LogLevel    string
}

type ServerConfig struct {
	Host         string
	Port         int
	ReadTimeout  time.Duration
	WriteTimeout time.Duration
	IdleTimeout  time.Duration
}

type DatabaseConfig struct {
	Host            string
	Port            int
	Name            string
	User            string
	Password        string
	MaxOpenConns    int
	MaxIdleConns    int
	ConnMaxLifetime time.Duration
}

type StorageConfig struct {
	UploadDirectory string
	MaxImageBytes   int64
}

type AuthConfig struct {
	JWTSecret         string
	JWTIssuer         string
	JWTAudience       string
	TokenTTL          time.Duration
	BootstrapName     string
	BootstrapEmail    string
	BootstrapPassword string
}

type CORSConfig struct {
	AllowedOrigins []string
}

func Load() (Config, error) {
	_ = godotenv.Load()

	environment := env("APP_ENV", "development")
	cfg := Config{
		App: AppConfig{
			Environment: environment,
			LogLevel:    env("LOG_LEVEL", "info"),
		},
		Server: ServerConfig{
			Host:         env("SERVER_HOST", "127.0.0.1"),
			Port:         envInt("SERVER_PORT", 8080),
			ReadTimeout:  envDuration("SERVER_READ_TIMEOUT", 10*time.Second),
			WriteTimeout: envDuration("SERVER_WRITE_TIMEOUT", 15*time.Second),
			IdleTimeout:  envDuration("SERVER_IDLE_TIMEOUT", 60*time.Second),
		},
		Database: DatabaseConfig{
			Host:            env("DB_HOST", "127.0.0.1"),
			Port:            envInt("DB_PORT", 3307),
			Name:            env("DB_NAME", "dalibra"),
			User:            env("DB_USER", "dalibra"),
			Password:        env("DB_PASSWORD", "dalibra_dev"),
			MaxOpenConns:    envInt("DB_MAX_OPEN_CONNS", 20),
			MaxIdleConns:    envInt("DB_MAX_IDLE_CONNS", 10),
			ConnMaxLifetime: envDuration("DB_CONN_MAX_LIFETIME", 30*time.Minute),
		},
		Auth: AuthConfig{
			JWTSecret:         env("JWT_SECRET", defaultJWTSecret),
			JWTIssuer:         env("JWT_ISSUER", "dalibra-api"),
			JWTAudience:       env("JWT_AUDIENCE", "dalibra-partner"),
			TokenTTL:          envDuration("JWT_TOKEN_TTL", 8*time.Hour),
			BootstrapName:     env("AUTH_ADMIN_NAME", "Administrador Dalibra"),
			BootstrapEmail:    env("AUTH_ADMIN_EMAIL", "admin@dalibra.local"),
			BootstrapPassword: env("AUTH_ADMIN_PASSWORD", defaultAdminPassword),
		},
		Storage: StorageConfig{
			UploadDirectory: env("UPLOAD_DIR", "./uploads"),
			MaxImageBytes:   int64(envInt("UPLOAD_MAX_IMAGE_MB", 8)) * 1024 * 1024,
		},
		CORS: CORSConfig{
			AllowedOrigins: envList("CORS_ALLOWED_ORIGINS", []string{
				"http://127.0.0.1:5173",
				"http://localhost:5173",
			}),
		},
	}

	if err := cfg.Validate(); err != nil {
		return Config{}, err
	}
	return cfg, nil
}

func (c Config) Validate() error {
	if c.Server.Port < 1 || c.Server.Port > 65535 {
		return fmt.Errorf("SERVER_PORT must be between 1 and 65535")
	}
	if c.Database.Host == "" || c.Database.Name == "" || c.Database.User == "" {
		return fmt.Errorf("database host, name and user are required")
	}
	if c.Database.Port < 1 || c.Database.Port > 65535 {
		return fmt.Errorf("DB_PORT must be between 1 and 65535")
	}
	if len(c.Auth.JWTSecret) < 32 {
		return fmt.Errorf("JWT_SECRET must contain at least 32 characters")
	}
	if c.Auth.JWTIssuer == "" || c.Auth.JWTAudience == "" {
		return fmt.Errorf("JWT issuer and audience are required")
	}
	if c.Auth.TokenTTL <= 0 {
		return fmt.Errorf("JWT_TOKEN_TTL must be greater than zero")
	}
	if isProduction(c.App.Environment) &&
		(c.Auth.JWTSecret == defaultJWTSecret ||
			c.Auth.BootstrapPassword == defaultAdminPassword) {
		return fmt.Errorf(
			"production requires custom JWT_SECRET and AUTH_ADMIN_PASSWORD values",
		)
	}
	if strings.TrimSpace(c.Storage.UploadDirectory) == "" {
		return fmt.Errorf("UPLOAD_DIR is required")
	}
	if c.Storage.MaxImageBytes < 1 {
		return fmt.Errorf("UPLOAD_MAX_IMAGE_MB must be greater than zero")
	}
	return nil
}

func isProduction(environment string) bool {
	switch strings.ToLower(strings.TrimSpace(environment)) {
	case "production", "prod", "live":
		return true
	default:
		return false
	}
}

func (c Config) LogLevel() slog.Level {
	switch strings.ToLower(c.App.LogLevel) {
	case "debug":
		return slog.LevelDebug
	case "warn":
		return slog.LevelWarn
	case "error":
		return slog.LevelError
	default:
		return slog.LevelInfo
	}
}

func (c DatabaseConfig) DSN() string {
	return fmt.Sprintf(
		"%s:%s@tcp(%s:%d)/%s?charset=utf8mb4&parseTime=True&loc=Local",
		c.User,
		c.Password,
		c.Host,
		c.Port,
		c.Name,
	)
}

func env(key, fallback string) string {
	if value, ok := os.LookupEnv(key); ok {
		return value
	}
	return fallback
}

func envInt(key string, fallback int) int {
	value, ok := os.LookupEnv(key)
	if !ok {
		return fallback
	}
	parsed, err := strconv.Atoi(value)
	if err != nil {
		return fallback
	}
	return parsed
}

func envDuration(key string, fallback time.Duration) time.Duration {
	value, ok := os.LookupEnv(key)
	if !ok {
		return fallback
	}
	parsed, err := time.ParseDuration(value)
	if err != nil {
		return fallback
	}
	return parsed
}

func envList(key string, fallback []string) []string {
	value, ok := os.LookupEnv(key)
	if !ok || strings.TrimSpace(value) == "" {
		return fallback
	}
	parts := strings.Split(value, ",")
	result := make([]string, 0, len(parts))
	for _, part := range parts {
		if trimmed := strings.TrimSpace(part); trimmed != "" {
			result = append(result, trimmed)
		}
	}
	return result
}
