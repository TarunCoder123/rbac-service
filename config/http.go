package config

import "os"

type HTTPConfig struct {
	Host    string
	Port    string
	GinMode string
}

func LoadHTTPConfig() *HTTPConfig {
	return &HTTPConfig{
		Host:    os.Getenv("HOST"),
		Port:    getEnvOrDefault("PORT", "7788"),
		GinMode: getEnvOrDefault("GIN_MODE", "release"),
	}
}
