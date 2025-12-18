package config

import (
	"fmt"
	"os"
	"strconv"
	"time"

	"github.com/joho/godotenv"
	"github.com/rs/zerolog"
)

type Config struct {
	Server   ServerConfig
	Database DatabaseConfig
	Supabase SupabaseConfig
	JWT      JWTConfig
	OTEL     OTELConfig
	Logger   zerolog.Logger
}

type ServerConfig struct {
	Port         string
	ReadTimeout  time.Duration
	WriteTimeout time.Duration
	IdleTimeout  time.Duration
}

type DatabaseConfig struct {
	Host     string
	Port     int
	User     string
	Password string
	Database string
	SSLMode  string
}

type SupabaseConfig struct {
	URL        string
	AnonKey    string
	ServiceKey string
}

type JWTConfig struct {
	Secret          string
	ExpirationHours int
}

type OTELConfig struct {
	Enabled      bool
	JaegerEndpoint string
	ServiceName  string
	Environment  string
}

func Load() (*Config, error) {
	// Cargar .env si existe
	if err := godotenv.Load(); err != nil {
		// No es error fatal si no existe .env
	}

	cfg := &Config{
		Server: ServerConfig{
			Port:         getEnvOrDefault("SERVER_PORT", "8080"),
			ReadTimeout:  getDurationOrDefault("SERVER_READ_TIMEOUT", 15*time.Second),
			WriteTimeout: getDurationOrDefault("SERVER_WRITE_TIMEOUT", 15*time.Second),
			IdleTimeout:  getDurationOrDefault("SERVER_IDLE_TIMEOUT", 60*time.Second),
		},
		Database: DatabaseConfig{
			Host:     getEnvOrDefault("DB_HOST", "localhost"),
			Port:     getIntOrDefault("DB_PORT", 5432),
			User:     getEnvOrDefault("DB_USER", "postgres"),
			Password: getEnvOrDefault("DB_PASSWORD", ""),
			Database: getEnvOrDefault("DB_NAME", "mercadosur"),
			SSLMode:  getEnvOrDefault("DB_SSL_MODE", "disable"),
		},
		Supabase: SupabaseConfig{
			URL:        getEnvOrDefault("SUPABASE_URL", ""),
			AnonKey:    getEnvOrDefault("SUPABASE_ANON_KEY", ""),
			ServiceKey: getEnvOrDefault("SUPABASE_SERVICE_KEY", ""),
		},
		JWT: JWTConfig{
			Secret:          getEnvOrDefault("JWT_SECRET", "your-secret-key"),
			ExpirationHours: getIntOrDefault("JWT_EXPIRATION_HOURS", 24),
		},
		OTEL: OTELConfig{
			Enabled:        getBoolOrDefault("OTEL_ENABLED", false),
			JaegerEndpoint: getEnvOrDefault("JAEGER_ENDPOINT", "http://localhost:14268/api/traces"),
			ServiceName:    getEnvOrDefault("OTEL_SERVICE_NAME", "mercadosur-api"),
			Environment:    getEnvOrDefault("OTEL_ENVIRONMENT", "development"),
		},
	}

	// Validar configuraciones requeridas
	if cfg.Supabase.URL == "" || cfg.Supabase.AnonKey == "" {
		return nil, fmt.Errorf("SUPABASE_URL and SUPABASE_ANON_KEY are required")
	}

	if cfg.JWT.Secret == "your-secret-key" {
		return nil, fmt.Errorf("JWT_SECRET must be set to a secure value")
	}

	return cfg, nil
}

func getEnvOrDefault(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func getIntOrDefault(key string, defaultValue int) int {
	if value := os.Getenv(key); value != "" {
		if intValue, err := strconv.Atoi(value); err == nil {
			return intValue
		}
	}
	return defaultValue
}

func getDurationOrDefault(key string, defaultValue time.Duration) time.Duration {
	if value := os.Getenv(key); value != "" {
		if duration, err := time.ParseDuration(value); err == nil {
			return duration
		}
	}
	return defaultValue
}

func getBoolOrDefault(key string, defaultValue bool) bool {
	if value := os.Getenv(key); value != "" {
		if boolValue, err := strconv.ParseBool(value); err == nil {
			return boolValue
		}
	}
	return defaultValue
}