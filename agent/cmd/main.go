package main

import (
	"log/slog"

	"github.com/scinca/Kosmos/internal/logger"
	"github.com/scinca/Kosmos/internal/version"
)

func main() {

	logs()
}

func logs() {
	logger.Setup()
	slog.Info("Starting application", "version", version.Version)
}
