package logger

import (
	"log/slog"
	"os"
)

func New(env string) *slog.Logger {
	var level slog.Level

	if env == "production" {
		level = slog.LevelInfo
	} else {
		level = slog.LevelDebug
	}

	opts := &slog.HandlerOptions{
		Level: level,
		AddSource: env != "production",
	}

	var handler slog.Handler

	if env == "production" {
		handler = slog.NewJSONHandler(os.Stdout, opts)
	}else{
		handler = slog.NewTextHandler(os.Stdout, opts)
	}

	return slog.New(handler)
}