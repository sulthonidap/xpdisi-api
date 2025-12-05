package helper

import (
	"os"
)

// GetEnv working with environment variable to set config on the fly
func GetEnv(key, fallback string) string {
	if val, ok := os.LookupEnv(key); ok {
		return val
	}
	return fallback
}
