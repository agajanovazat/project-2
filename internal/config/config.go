package config

import (
	"context"
	"os"
	"time"

	"github.com/joho/godotenv"
)

type Config struct {
	PORT        string

	DB_HOST     string
	DB_NAME     string
	DB_PASSWORD string
	DB_PORT     string
	DB_USER     string

	ACCESS_KEY  string
	ACCESS_TIME time.Duration

	REFRESH_KEY  string
	REFRESH_TIME time.Duration
}

var Cfg Config

func InitConfig(ctx *context.Context) (*Config, error) {
	err := godotenv.Load(".env")
	if err != nil {
		return nil, err
	}
	accessTimeStr:=os.Getenv("ACCESS_TIME")
	refreshTimeStr:=os.Getenv("REFRESH_TIME")
	at, _ := time.ParseDuration(accessTimeStr)
	rt, _ := time.ParseDuration(refreshTimeStr)
	cfg := Config{
		PORT:        os.Getenv("PORT"),
		DB_HOST:     os.Getenv("DB_HOST"),
		DB_NAME:     os.Getenv("DB_NAME"),
		DB_PASSWORD: os.Getenv("DB_PASSWORD"),
		DB_PORT:     os.Getenv("DB_PORT"),
		DB_USER:     os.Getenv("DB_USER"),

		ACCESS_KEY:  os.Getenv("ACCESS_KEY"),
		ACCESS_TIME: at,

		REFRESH_KEY:  os.Getenv("REFRESH_KEY"),
		REFRESH_TIME: rt,
	}
	Cfg = cfg
	return &cfg, nil
}
