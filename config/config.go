package config

import (
	"fmt"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	DatabaseURL      string
	DatabasePort     string
	DatabaseUsername string
	DatabasePassword string
	DatabaseName     string
	AppPort          string
	JWTSecret        string
}

func LoadConfig() (*Config, error) {
	godotenv.Load()
	cfg := Config{
		DatabaseURL:      os.Getenv("DATABASE_URL"),
		DatabasePort:     os.Getenv("DATABASE_PORT"),
		DatabaseUsername: os.Getenv("DATABASE_USERNAME"),
		DatabasePassword: os.Getenv("DATABASE_PASSWORD"),
		DatabaseName:     os.Getenv("DATABASE_NAME"),
		AppPort:          os.Getenv("APP_PORT"),
		JWTSecret:        os.Getenv("JWT_SECRET"),
	}
	if cfg.DatabasePassword == "" {
		return nil, fmt.Errorf("missing database password")
	}
	if cfg.AppPort == "" {
		return nil, fmt.Errorf("missing appport")
	}
	if cfg.JWTSecret == "" {
		return nil, fmt.Errorf("missing jwt secret key")
	}
	return &cfg, nil
}

func (c *Config) DSN() string {
	return fmt.Sprintf("postgres://%s:%s@%s:%s/%s?sslmode=disable",
		c.DatabaseUsername,
		c.DatabasePassword,
		c.DatabaseURL,
		c.DatabasePort,
		c.DatabaseName,
	)
}
