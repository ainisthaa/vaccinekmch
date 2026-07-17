package conf

import (
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	APP_NAME string
	APP_PORT string

	SERVICE_DB_HOST string
	SERVICE_DB_PORT string
	SERVICE_DB_USER string
	SERVICE_DB_PASS string
	SERVICE_DB_NAME string
}

func NewConfig() (*Config, error) {
	_ = godotenv.Load()
	return &Config{
		APP_NAME: getEnv("APP_NAME", "vaccinework-api"),
		APP_PORT: getEnv("APP_PORT", "8081"),

		SERVICE_DB_HOST: getEnv("SERVICE_DB_HOST", "localhost"),
		SERVICE_DB_PORT: getEnv("SERVICE_DB_PORT", "3306"),
		SERVICE_DB_USER: getEnv("SERVICE_DB_USER", "vaccineuser"),
		SERVICE_DB_PASS: getEnv("SERVICE_DB_PASS", "password"),
		SERVICE_DB_NAME: getEnv("SERVICE_DB_NAME", "vaccinework"),
	}, nil
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
