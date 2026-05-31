package config

import "os"

type DBConfig struct {
	DSN             string
	MaxOpenConns    int
	MaxIdleConns    int
	ConnMaxLifetime int // minute
}

func LoadDBConfig() *DBConfig {
	return &DBConfig{
		DSN:             os.Getenv("DB_DSN"),
		MaxOpenConns:    25,
		MaxIdleConns:    10,
		ConnMaxLifetime: 30,
	}
}
