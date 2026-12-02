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
	if key == "" {
		return fallback
	}

	return os.Getenv(key)
}

func GetInt(
	key string,
	fallback int,
) int {
	if key == "" {
		return fallback
	}

	value := os.Getenv(key)

	valueAsInt, _ := strconv.Atoi(value)

	return valueAsInt
}

func GetDuration(
	key string,
	fallback time.Duration,
) time.Duration {
	if key == "" {
		return fallback
	}

	value := os.Getenv(key)

	valueAsDuration, _ := time.ParseDuration(value)

	return valueAsDuration
}
