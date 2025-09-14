package config

import (
	"os"
	"strconv"
	"strings"
)

type Config struct {
	DBHost       string
	DBPort       int
	DBName       string
	DBUser       string
	DBPassword   string
	KafkaBrokers []string
}

func LoadConfig() *Config {
	return &Config{
		DBHost:       getEnv("DB_HOST", "localhost"),
		DBPort:       getEnvAsInt("DB_PORT", 5432),
		DBName:       getEnv("DB_NAME", "orders"),
		DBUser:       getEnv("DB_USER", "order_user"),
		DBPassword:   getEnv("DB_PASSWORD", "order_password"),
		KafkaBrokers: getEnvAsSlice("KAFKA_BROKERS", []string{"localhost:9092"}, ","),
	}
}

func getEnv(key, defaultValue string) string {
	if value, exists := os.LookupEnv(key); exists {
		return value
	}
	return defaultValue
}

func getEnvAsInt(key string, defaultValue int) int {
	valueStr := getEnv(key, "")
	if value, err := strconv.Atoi(valueStr); err == nil {
		return value
	}
	return defaultValue
}

func getEnvAsSlice(key string, defaultValue []string, separator string) []string {
	valueStr := getEnv(key, "")
	if valueStr == "" {
		return defaultValue
	}
	return strings.Split(valueStr, separator)
}
