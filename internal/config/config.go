package config

import (
	"fmt"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	Port   string
	DBUser string
	DBPass string
	DBHost string
	DBPort string
	DBName string
}

func Load() Config {
	godotenv.Load() // .env file theke os environment e load kore

	return Config{
		Port:   get("APP_PORT", "8080"),
		DBUser: get("DB_USER", "root"),
		DBPass: get("DB_PASS", ""),
		DBHost: get("DB_HOST", "127.0.0.1"),
		DBPort: get("DB_PORT", "3306"),
		DBName: get("DB_NAME", "todo_api"),
	}
}

// Laravel er env('KEY', 'default') er moto
func get(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func (c Config) DSN() string {
	return fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?parseTime=true",
		c.DBUser, c.DBPass, c.DBHost, c.DBPort, c.DBName)
}