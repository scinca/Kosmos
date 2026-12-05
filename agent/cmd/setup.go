package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"time"

	"github.com/scinca/Kosmos/internal/identity"
	"github.com/scinca/Kosmos/internal/logger"
	"github.com/scinca/Kosmos/internal/transport"
	"github.com/scinca/Kosmos/internal/version"
)

func init_logging() {
	logger.Setup()
	slog.Info("starting application", "version", version.Version)
}

// runCycle is the main application loop
func runCycle(ctx context.Context) {
	ticker := time.NewTicker(1 * time.Second)
	for {
		select {
		case <-ctx.Done():
			slog.Info("shutting down application")
			return
		case <-ticker.C:
			fmt.Printf("Time: %s\n", time.Now().Format(time.RFC3339))
		}
	}
}

func load_identity(ctx context.Context) *transport.ApiClient {
	d := os.TempDir() //temporary
	id, err := identity.Load(d)
	if err != nil {
		if errors.Is(err, identity.ErrNotEnrolled) {
			csrPEM, err := id.BeginEnrollment()
			if err != nil {
				panic("err")
			}
			data, err := transport.SendCSR(ctx, csrPEM, "ABCDEF")
			if err != nil {
				slog.Error("error", "message", err)
			}
			id.CompleteEnrollment(data)
		}

	}
	return transport.New(id, "http://localhost:3000")
}
