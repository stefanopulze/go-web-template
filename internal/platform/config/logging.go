package config

import (
	"log/slog"
	"os"
	"strings"
)

var logger *slog.Logger

type LogConfig struct {
	Level  string `yaml:"level" env:"LOG_LEVEL" env-default:"info"`
	Format string `yaml:"format" env:"LOG_FORMAT" env-default:"console"`
}

func configureLogging(config LogConfig) {
	var handler slog.Handler
	logConfig := &slog.HandlerOptions{
		Level: logLevel(config.Level),
	}

	if config.Format == "json" {
		handler = slog.NewJSONHandler(os.Stdout, logConfig)
	} else {
		handler = slog.NewTextHandler(os.Stdout, logConfig)
	}

	logger = slog.New(handler)
	slog.SetDefault(logger)
}

func logLevel(l string) slog.Level {
	switch strings.ToLower(l) {
	case "debug":
		return slog.LevelDebug
	case "warn":
		return slog.LevelError
	default:
		return slog.LevelInfo
	}
}
