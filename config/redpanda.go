package config

import "os"

type RedpandaConfig struct {
	Broker    string
	Topics    string
	JWTSecret string
	Username  string
	Password  string
	TLS       bool
}

func LoadRedpandaConfig() *RedpandaConfig {
	return &RedpandaConfig{
		Broker:    os.Getenv("REDPANDA_BROKER"),
		Topics:    os.Getenv("REDPANDA_TOPICS"),
		JWTSecret: os.Getenv("REDPANDA_JWT_SECRET"),
		Username:  os.Getenv("REDPANDA_USERNAME"),
		Password:  os.Getenv("REDPANDA_PASSWORD"),
		TLS:       os.Getenv("REDPANDA_TLS") == "true",
	}
}
