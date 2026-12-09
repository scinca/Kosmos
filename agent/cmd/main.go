package main

import (
	"context"
	"flag"
	"os"
	"os/signal"
	"syscall"

	"github.com/scinca/Kosmos/internal/logger"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	logger.Setup()

	flag.Parse()

	dir := os.TempDir()
	app := newApplication(ctx, dir)
	app.run(ctx)
}
