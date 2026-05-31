package config

import "os"

type RedisConfig struct {
	Host     string
	Password string
	Secret   string
	Cluster  bool
	TLS      bool
}

func LoadRedisConfig() *RedisConfig {
	return &RedisConfig{
		Host:     getEnvOrDefault("REDIS_HOST", "localhost:6379"),
		Password: os.Getenv("REDIS_AUTH"),
		Secret:   os.Getenv("SESSION_STORE_SECRET"),
		Cluster:  os.Getenv("REDIS_CLUSTER") == "true",
		TLS:      os.Getenv("REDIS_TLS") == "true",
	}
}
