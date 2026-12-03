package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/scinca/Kosmos/internal/logger"
	"github.com/scinca/Kosmos/internal/version"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	logs()

	run(ctx)
}

func logs() {
	logger.Setup()
	slog.Info("Starting application", "version", version.Version)
}

func run(ctx context.Context) {
	fmt.Print(&ctx) // temporary so it compiles
}
