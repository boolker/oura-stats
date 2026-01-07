package config

import (
	"fmt"
	"os"
	"strconv"
	"time"
)

type Config struct {
	OuraAPIToken    string
	FetchInterval   time.Duration
	DataDirectory   string
	StartDate       string
	EndDate         string
}

func Load() (*Config, error) {
	apiToken := os.Getenv("OURA_API_TOKEN")
	if apiToken == "" {
		return nil, fmt.Errorf("OURA_API_TOKEN environment variable is required")
	}

	intervalMinutes := getEnvAsInt("FETCH_INTERVAL_MINUTES", 60)
	dataDir := getEnv("DATA_DIRECTORY", "./data")
	startDate := getEnv("START_DATE", time.Now().AddDate(0, 0, -7).Format("2006-01-02"))
	endDate := getEnv("END_DATE", time.Now().Format("2006-01-02"))

	return &Config{
		OuraAPIToken:  apiToken,
		FetchInterval: time.Duration(intervalMinutes) * time.Minute,
		DataDirectory: dataDir,
		StartDate:     startDate,
		EndDate:       endDate,
	}, nil
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func getEnvAsInt(key string, defaultValue int) int {
	valueStr := os.Getenv(key)
	if valueStr == "" {
		return defaultValue
	}
	value, err := strconv.Atoi(valueStr)
	if err != nil {
		return defaultValue
	}
	return value
}
