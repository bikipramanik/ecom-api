package env

import "os"

// GetString reads an environment variable by key, or returns fallback if it is not set.
func GetString(key, fallback string) string {
	if val := os.Getenv(key); val != "" {
		return val
	}
	return fallback
}
