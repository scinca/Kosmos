package main

import (
	"context"
	"os"
	"os/signal"
	"syscall"

	"github.com/scinca/Kosmos/internal/logger"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	logger.Setup()
	app := start(ctx, os.TempDir())

	app.load_identity(ctx)
	app.runCycle(ctx)
}
