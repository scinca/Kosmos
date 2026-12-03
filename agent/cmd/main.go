package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/scinca/Kosmos/internal/logger"
	"github.com/scinca/Kosmos/internal/version"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	logs()
	run_cycle(ctx)
	ticker := time.NewTicker(1 * time.Second)

	for {
		select {
		case <-ctx.Done():
			slog.Info("shutting down application")
			return
		case <-ticker.C:
			run_cycle(ctx)
		}
	}
}

func logs() {
	logger.Setup()
	slog.Info("starting application", "version", version.Version)
}

// run_cycle is the main application loop
func run_cycle(ctx context.Context) {
	fmt.Println(time.Now().Format(time.RFC3339))
}
