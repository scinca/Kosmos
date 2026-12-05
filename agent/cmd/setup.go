package main

import (
	"context"
	"errors"
	"log/slog"
	"time"

	"github.com/scinca/Kosmos/internal/identity"
	"github.com/scinca/Kosmos/internal/logger"
	"github.com/scinca/Kosmos/internal/transport"
	"github.com/scinca/Kosmos/internal/version"
)

type application struct {
	log *slog.Logger
	cl  *transport.ApiClient
	id  *identity.Identity
}

func start(ctx context.Context, dir string) *application {
	app := &application{
		log: logger.NewModuleLogger("application"),
	}
	app.log.Info("starting", "version", version.Version)
	app.load_identity(ctx, dir)
	app.cl = transport.New(app.id, "http://localhost:3000")

	return app
}

// runCycle is the main application loop
func (a *application) runCycle(ctx context.Context) {
	ticker := time.NewTicker(5 * time.Second)
	for {
		select {
		case <-ctx.Done():
			a.log.Info("shutting down")
			return
		case <-ticker.C:
			a.log.Info("running cycle")
		}
	}
}

func (a *application) load_identity(ctx context.Context, d string) {
	id, err := identity.Load(d)
	a.id = id

	if err != nil {
		if errors.Is(err, identity.ErrNotEnrolled) {
			csrPEM, err := a.id.BeginEnrollment()
			if err != nil {
				a.log.Error("begin enrollment failed", "error", err)
			}
			data, err := transport.SendCSR(ctx, csrPEM, "ABCDEF") // change before going prod
			if err != nil {
				a.log.Error("sending csr failed", "message", err)
			}
			a.id.CompleteEnrollment(data)
		}
	}
}
