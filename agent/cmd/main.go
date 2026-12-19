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

	flag.Parse()
	os.Exit(run())
}

func run() int {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	logger.Setup()

	if cannotRun() {
		slog.Default().Error("agent must run as root")
		return 1
	}

	dir := os.TempDir()
	app, err := application.New(ctx, dir)
	if err != nil {
		slog.Default().Error("setup failed", "error", err)
		return 1
	}

	if err := app.Start(ctx); err != nil {
		return 1
	}
	return 0
}

func cannotRun() bool {
	//goland:noinspection GoBoolExpressions
	return version.Version != "dev" && os.Geteuid() != 0
}
