package config

import (
	"errors"
	"os"
	"strconv"
)

type Config struct {
	MySQLDSN     string
	JWTSecret    string
	AppOrigin    string
	CookieSecure bool
}
//配置加载
func Load() (Config, error) {
	cfg := Config{
		MySQLDSN:  os.Getenv("MYSQL_DSN"),
		JWTSecret: os.Getenv("JWT_SECRET"),
		AppOrigin: os.Getenv("APP_ORIGIN"),
	}

	if cfg.MySQLDSN == "" {
		return Config{}, errors.New("请设置 MYSQL_DSN")
	}
	if cfg.JWTSecret == "" {
		return Config{}, errors.New("请设置 JWT_SECRET")
	}
	if cfg.AppOrigin == "" {
		return Config{}, errors.New("请设置 APP_ORIGIN，例如 http://192.168.21.129:8080")
	}

	value := os.Getenv("COOKIE_SECURE")
	if value == "" {
		value = "false"
	}

	var err error
	cfg.CookieSecure, err = strconv.ParseBool(value)
	if err != nil {
		return Config{}, errors.New("COOKIE_SECURE 必须是 true 或 false")
	}

	return cfg, nil
}
