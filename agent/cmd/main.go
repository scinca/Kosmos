package main

import (
	"context"
	"flag"
	"os"
	"os/signal"
	"syscall"

	"github.com/scinca/Kosmos/internal/logger"
	"github.com/scinca/Kosmos/internal/version"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	logger.Setup()

	flag.Parse()
	if !(os.Geteuid() == 0 && version.Version != "dev") {
		logger.NewModuleLogger("main").Error("agent must run as root")
		os.Exit(1)
	}

	dir := os.TempDir()
	app := newApplication(ctx, dir)
	app.run(ctx)
}
