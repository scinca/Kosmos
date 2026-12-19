package main

import (
	"context"
	"flag"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/scinca/Kosmos/agent/internal/application"
	"github.com/scinca/Kosmos/agent/internal/logger"
	"github.com/scinca/Kosmos/agent/internal/version"
)

func main() {
	os.Exit(run())
}

func run() int {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	logger.Setup()

	flag.Parse()

	if version.Version != "dev" && os.Geteuid() != 0 {
		slog.Default().Error("agent must run as root")
		return 1
	}

	dir := os.TempDir()
	app, err := application.New(ctx, dir)
	if err != nil {
		slog.Default().Error("setup failed", "error", err)
		os.Exit(1)
	}

	return app.Start(ctx)
}
