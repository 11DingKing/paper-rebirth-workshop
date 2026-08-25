package config

import "os"

type Config struct {
	Addr, DatabasePath, SessionSecret string
	WorkerIntervalSeconds             int
}

func Load() Config {
	c := Config{Addr: ":8080", DatabasePath: "paper-rebirth.db", SessionSecret: "local-development-secret", WorkerIntervalSeconds: 2}
	if v := os.Getenv("APP_ADDR"); v != "" {
		c.Addr = v
	}
	if v := os.Getenv("APP_DATABASE"); v != "" {
		c.DatabasePath = v
	}
	if v := os.Getenv("APP_SESSION_SECRET"); v != "" {
		c.SessionSecret = v
	}
	return c
}
