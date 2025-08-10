package configs

import (
	"fmt"
	"log/slog"
	"os"
	"time"
)

type Config struct {
	DatabaseURL string
	SchemaPath  string
	JWT         JWTConfig
	GRPC        GRPCConfig
}

type JWTConfig struct {
	SecretKey            string
	AccessTokenDuration  time.Duration
	RefreshTokenDuration time.Duration
}

type GRPCConfig struct {
	Address string
	Timeout time.Duration
}

const minSecretKeySize = 32

func NewConfig() (config Config) {
	config.DatabaseURL = os.Getenv("DATABASE_URL")
	if config.DatabaseURL == "" {
		panic("DATABASE_URL not specified in .env") // postgres://user:password@host:port/database?sslmode=disable
	}
	config.SchemaPath = os.Getenv("SCHEMA_PATH")
	if config.SchemaPath == "" {
		config.SchemaPath = "../internal/db/schema.sql"
	}

	jwt := JWTConfig{}
	jwt.SecretKey = os.Getenv("SECRET_KEY")
	if jwt.SecretKey == "" || len(jwt.SecretKey) < minSecretKeySize {
		jwt.SecretKey = "01234567890123456789012345678901"
		slog.Error(fmt.Sprintf("SECRET_KEY must be at least %d characters. Using default secret key", minSecretKeySize))
	}
	jwt.AccessTokenDuration = parseDuration(os.Getenv("ACCESS_TTL"), 15*time.Minute)
	jwt.RefreshTokenDuration = parseDuration(os.Getenv("REFRESH_TTL"), 24*time.Hour)
	config.JWT = jwt

	gRPCConfig := GRPCConfig{}
	gRPCConfig.Address = os.Getenv("ADDRESS")
	if gRPCConfig.Address == "" {
		gRPCConfig.Address = "localhost:8081"
	}
	gRPCConfig.Timeout = parseDuration(os.Getenv("TIMEOUT"), time.Second*10)
	config.GRPC = gRPCConfig

	return config
}

func parseDuration(envString string, defaultDuration time.Duration) time.Duration {
	if envString == "" {
		return defaultDuration
	}
	duration, err := time.ParseDuration(envString)
	if err != nil {
		slog.Error(fmt.Sprintf("Duration parsing error: %v", err))
		return defaultDuration
	}
	return duration
}
