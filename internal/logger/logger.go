package logger

import (
	"log/slog"
	"os"
)

var Log *slog.Logger

func Init(debug bool) {
	opts := &slog.HandlerOptions{
		Level: slog.LevelInfo,
	}
	if debug {
		opts.Level = slog.LevelDebug
	}
	// Use TextHandler for CLI readability, JSON for logs
	handler := slog.NewTextHandler(os.Stderr, opts)
	Log = slog.New(handler)
}
