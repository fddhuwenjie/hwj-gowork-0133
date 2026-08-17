package config

import (
	"os"
)

type Config struct {
	Port     string
	DBPath   string
	LogLevel string
}

func Load() Config {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	dbPath := os.Getenv("DB_PATH")
	if dbPath == "" {
		dbPath = "cryo.db"
	}
	logLevel := os.Getenv("LOG_LEVEL")
	if logLevel == "" {
		logLevel = "info"
	}
	return Config{
		Port:     port,
		DBPath:   dbPath,
		LogLevel: logLevel,
	}
}
