package config

import (
	"os"
	"strconv"
	"time"
)

type Config struct {
	Port                string
	DatabaseURL         string
	MigrationsPath      string
	WebhookURL          string
	SimulatorEnabled    bool
	SimulatorCityLat    float64
	SimulatorCityLon    float64
	ShutdownTimeout     time.Duration
	DedupWindow         time.Duration
	VehicleOfflineAfter time.Duration
}

func Load() Config {
	return Config{
		Port:                getEnv("PORT", "8080"),
		DatabaseURL:         getEnv("DATABASE_URL", "postgres://postgres:postgres@localhost:5432/fleet_monitor?sslmode=disable"),
		MigrationsPath:      getEnv("MIGRATIONS_PATH", "./migrations"),
		WebhookURL:          os.Getenv("CRITICAL_WEBHOOK_URL"),
		SimulatorEnabled:    getEnvBool("SIMULATOR_ENABLED", true),
		SimulatorCityLat:    getEnvFloat("SIMULATOR_CITY_LAT", 43.238949),
		SimulatorCityLon:    getEnvFloat("SIMULATOR_CITY_LON", 76.889709),
		ShutdownTimeout:     10 * time.Second,
		DedupWindow:         getEnvDuration("DEDUP_WINDOW", 90*time.Second),
		VehicleOfflineAfter: getEnvDuration("VEHICLE_OFFLINE_AFTER", 15*time.Second),
	}
}

func getEnv(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}

func getEnvBool(key string, fallback bool) bool {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}
	parsed, err := strconv.ParseBool(value)
	if err != nil {
		return fallback
	}
	return parsed
}

func getEnvFloat(key string, fallback float64) float64 {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}
	parsed, err := strconv.ParseFloat(value, 64)
	if err != nil {
		return fallback
	}
	return parsed
}

func getEnvDuration(key string, fallback time.Duration) time.Duration {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}
	parsed, err := time.ParseDuration(value)
	if err != nil {
		return fallback
	}
	return parsed
}
