package main

import (
	"context"
	"os"
	"os/signal"
	"syscall"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	init_logging()

	client := load_identity(ctx)
	client.DoSth()
	runCycle(ctx)
}
