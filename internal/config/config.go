package config

import (
	"errors"
	"os"
)

type Config struct {
	MySQLDSN string
}

func Load() (Config, error) {
	cfg := Config{
		MySQLDSN: os.Getenv("MYSQL_DSN"),
	}
	if cfg.MySQLDSN == "" {
		return Config{}, errors.New("请设置 MYSQL_DSN 环境变量")
	}
	return cfg, nil
}
