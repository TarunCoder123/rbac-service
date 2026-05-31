package config

import "os"

type Config struct {
    DB        *DBConfig
    HTTP      *HTTPConfig
    JWT       *SessionConfig
    REDIS     *RedisConfig
    REDPANDA  *RedpandaConfig
    AUTHRULES string
}

func NewConfig() *Config {
    return &Config{
        DB:        LoadDBConfig(),
        HTTP:      LoadHTTPConfig(),
        JWT:       LoadJWTConfig(),
        REDIS:     LoadRedisConfig(),
        REDPANDA:  LoadRedpandaConfig(),
        AUTHRULES: getEnvOrDefault("AUTH_RULES", "config/auth_rules.yml"),
    }
}

func getEnvOrDefault(key, defaultVal string) string {
    if v := os.Getenv(key); v != "" {
        return v
    }
    return defaultVal
}