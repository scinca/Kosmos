package logger

import (
	"log/slog"
	"os"
)

func Setup() {
	options := &slog.HandlerOptions{
		Level:     slog.LevelInfo,
		AddSource: true,
	}

	handler := slog.NewJSONHandler(os.Stdout, options)

	logger := slog.New(handler)
	slog.SetDefault(logger)
}

func NewModuleLogger(moduleName string) *slog.Logger {
	return slog.Default().With("module", moduleName)
}
