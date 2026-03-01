package config

import (
	"os"
	"strconv"
	"time"
)

type Config struct {
	Port               string
	DataDir            string
	OutputFormat       string
	BatchInterval      time.Duration
	FlushCheckInterval time.Duration
}

func Load() *Config {
	port := getEnv("PORT", "8080")
	dataDir := getEnv("DATA_DIR", "./data")
	outputFormat := getEnv("OUTPUT_FORMAT", "csv")
	intervalMin := getEnvAsInt("BATCH_INTERVAL_MINUTES", 5)

	return &Config{
		Port:               port,
		DataDir:            dataDir,
		OutputFormat:       outputFormat,
		BatchInterval:      time.Duration(intervalMin) * time.Minute,
		FlushCheckInterval: 30 * time.Second,
	}
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func getEnvAsInt(key string, defaultValue int) int {
	if value := os.Getenv(key); value != "" {
		if intVal, err := strconv.Atoi(value); err == nil {
			return intVal
		}
	}
	return defaultValue
}
