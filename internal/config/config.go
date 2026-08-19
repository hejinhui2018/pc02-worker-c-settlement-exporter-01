package config

import "time"

type Config struct {
	RootDir  string
	Addr     string
	PageSize int
	Timeout  time.Duration
}

func (c Config) WithDefaults() Config {
	if c.RootDir == "" {
		c.RootDir = "."
	}
	if c.Addr == "" {
		c.Addr = "127.0.0.1:8099"
	}
	if c.PageSize <= 0 {
		c.PageSize = 64
	}
	if c.Timeout <= 0 {
		c.Timeout = 10 * time.Second
	}
	return c
}
