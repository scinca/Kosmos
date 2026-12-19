package main

import (
	"context"
	"flag"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/scinca/Kosmos/agent/internal/application"
	"github.com/scinca/Kosmos/agent/internal/shared/logger"
	"github.com/scinca/Kosmos/agent/internal/version"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	flag.Parse()

	rc := run(ctx)
	os.Exit(rc)
}

func run(ctx context.Context) int {
	logger.Setup()

	if cantRun() {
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

func cantRun() bool {
	//goland:noinspection GoBoolExpressions
	return version.Version != "dev" && os.Geteuid() != 0
}
