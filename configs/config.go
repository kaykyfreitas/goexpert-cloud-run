package configs

import (
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	Port          string
	WeatherAPIKey string
}

func Load() Config {
	_ = godotenv.Load()

	return Config{
		Port:          env("PORT", "8080"),
		WeatherAPIKey: os.Getenv("WEATHER_API_KEY"),
	}
}

func env(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
