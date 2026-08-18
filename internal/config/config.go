package config

import (
	"os"
)

// Config 保存服务运行配置。
type Config struct {
	Port   string
	DBPath string
}

// Load 从环境变量读取配置，提供默认值。
func Load() Config {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	dbPath := os.Getenv("DB_PATH")
	if dbPath == "" {
		dbPath = "./data/cryo.db"
	}
	return Config{
		Port:   port,
		DBPath: dbPath,
	}
}
