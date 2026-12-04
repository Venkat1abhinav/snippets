package utils

import (
	"os"
	"strconv"
	"time"
)

func GetString(
	key string,
	fallback string,
) string {
	if value, ok := os.LookupEnv(key); ok {
		return value
	}
	return fallback
}

func GetInt(
	key string,
	fallback int,
) int {
	value, ok := os.LookupEnv(key)

	if !ok || value == "" {
		return fallback
	}

	valueAsInt, _ := strconv.Atoi(value)

	return valueAsInt
}

func GetDuration(
	key string,
	fallback time.Duration,
) time.Duration {
	value, ok := os.LookupEnv(key)

	if !ok || value == "" {
		return fallback
	}

	valueAsDuration, _ := time.ParseDuration(value)

	return valueAsDuration
}
