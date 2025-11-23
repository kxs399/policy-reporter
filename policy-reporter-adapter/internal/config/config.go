package config

import (
	"fmt"
	"os"
	"strconv"
)

// Config holds all configuration for our adapter

// Config holds all configuration for our adapter
type Config struct {
	Port int

	ReportsServerURL     string
	ReportsServerSkipTLS bool

	KubernetesURL     string
	KubernetesSkipTLS bool

	LogLevel string
}

func Load() *Config {
	// For brevity, returning a config with default values.
	// In a real implementation, this would read from environment variables or a config file.
	return &Config{
		Port:                 getEnvInt("ADAPTER_PORT", 8080),
		ReportsServerURL:     getEnvString("REPORTS_SERVER_URL", "https://kyverno-reports-server.reports-server.svc.cluster.local"),
		ReportsServerSkipTLS: getEnvBool("REPORTS_SERVER_SKIP_TLS", true),
		KubernetesURL:        getEnvString("KUBERNETES_URL", "https://kubernetes.default.svc"),
		KubernetesSkipTLS:    getEnvBool("KUBERNETES_SKIP_TLS", true),
		LogLevel:             getEnvString("LOG_LEVEL", "info"),
	}
}

func getEnvBool(key string, defaultValue bool) bool {
	if value := os.Getenv(key); value != "" {
		if boolValue, err := strconv.ParseBool(value); err == nil {
			return boolValue
		}
		fmt.Printf("Warning: invalid boolean value for %s: %s, using default %t\n", key, value, defaultValue)
	}
	return defaultValue
}

func getEnvString(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func getEnvInt(key string, defaultValue int) int {
	if value := os.Getenv(key); value != "" {
		if intValue, err := strconv.Atoi(value); err == nil {
			return intValue
		}
		fmt.Printf("Warning: invalid integer value for %s: %s, using default %d\n", key, value, defaultValue)
	}
	return defaultValue
}
