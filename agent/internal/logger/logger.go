package logger

import (
	"log/slog"
	"os"

	"github.com/scinca/Kosmos/agent/internal/version"
)

func Setup() {
	options := &slog.HandlerOptions{
		Level:     slog.LevelInfo,
		AddSource: true,
	}

	var handler slog.Handler

	//goland:noinspection GoBoolExpressions
	if version.Version == "dev" {
		options.Level = slog.LevelDebug
		handler = slog.NewTextHandler(os.Stdout, options)
	} else {
		handler = slog.NewJSONHandler(os.Stdout, options)
	}

	logger := slog.New(handler)
	slog.SetDefault(logger)
}

func NewModuleLogger(moduleName string) *slog.Logger {
	return slog.Default().With("module", moduleName)
}
