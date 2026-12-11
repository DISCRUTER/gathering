// Package config imports env variables
package config

import (
	"errors"
	"os"
)

// Config struct stores enviroment variables
type Config struct {
	Addr string
	DatabaseURL string
}

// Errors
var (
	ErrDatabaseURLNotFound = errors.New("DATABASE_URL is required")
)

func Load() (Config, error) {
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		return Config{}, ErrDatabaseURLNotFound
	}
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	return Config{":" + port, dsn}, nil
}
