package config

import (
    "os"
    "strconv"
)

type SessionConfig struct {
    Secret        string
    KeyPrefix     string
    SessionName   string
    SessionMaxAge int    // minutes
    TLD           string
    HttpOnly      bool
    Secure        bool
    SameSite      string
}

func LoadJWTConfig() *SessionConfig {
    maxAge, _ := strconv.Atoi(getEnvOrDefault("SESSION_MAX_AGE", "1440")) // 24h default
    return &SessionConfig{
        Secret:        os.Getenv("JWT_SECRET"),
        KeyPrefix:     getEnvOrDefault("SESSION_KEY_PREFIX", "session:"),
        SessionName:   getEnvOrDefault("SESSION_NAME", "access_token"),
        SessionMaxAge: maxAge,
        TLD:           os.Getenv("SESSION_DOMAIN"),
        HttpOnly:      os.Getenv("SESSION_HTTP_ONLY") != "false",
        Secure:        os.Getenv("SESSION_SECURE") == "true",
        SameSite:      getEnvOrDefault("SESSION_SAME_SITE", "Lax"),
    }
}