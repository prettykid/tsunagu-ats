// Package config は環境変数から設定を読み込む。
package config

import (
	"fmt"
	"os"
	"strconv"
)

type Config struct {
	ListenAddr string
	DBAddr     string
	DBName     string
	DBUser     string
	DBPassword string
	DemoMode   bool
	// GeminiKey が空の場合はMockで動作する。
	GeminiKey   string
	GeminiModel string
}

func Load() (Config, error) {
	demo, err := strconv.ParseBool(env("DEMO_MODE", "false"))
	if err != nil {
		return Config{}, fmt.Errorf("DEMO_MODE は true か false を指定してください: %w", err)
	}
	c := Config{
		ListenAddr:  env("LISTEN_ADDR", ":8080"),
		DBAddr:      env("DB_ADDR", "127.0.0.1:13306"),
		DBName:      env("DB_NAME", "tsunagu"),
		DBUser:      env("DB_USER", "tsunagu"),
		DBPassword:  os.Getenv("DB_PASSWORD"),
		DemoMode:    demo,
		GeminiKey:   os.Getenv("GEMINI_API_KEY"),
		GeminiModel: env("GEMINI_MODEL", "gemini-3.5-flash-lite"),
	}
	if c.DBPassword == "" {
		return Config{}, fmt.Errorf("DB_PASSWORD が設定されていません")
	}
	return c, nil
}

func env(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
