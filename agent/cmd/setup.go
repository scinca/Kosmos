package main

import (
	"context"
	"errors"
	"flag"
	"log/slog"
	"os"
	"time"

	"github.com/scinca/Kosmos/internal/identity"
	"github.com/scinca/Kosmos/internal/logger"
	"github.com/scinca/Kosmos/internal/transport"
	"github.com/scinca/Kosmos/internal/version"
)

var enrollmentToken = flag.String("token", "", "A token it will only be used for enrollment")

// application is the central struct that contains all the "fields" that need to persist throughout the applications lifetime
type application struct {
	log *slog.Logger
	cl  *transport.ApiClient
	id  *identity.Identity
}

func newApplication(ctx context.Context, dir string) *application {
	app := &application{
		log: logger.NewModuleLogger("application"),
	}
	app.log.Info("starting", "version", version.Version)

	app.loadIdentity(ctx, dir) // sets the id field

	app.cl = transport.New(app.id, "http://localhost:3000")
	return app
}

// run is the main application loop
func (a *application) run(ctx context.Context) {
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

func (a *application) loadIdentity(ctx context.Context, d string) {
	id, err := identity.Load(d)
	a.id = id

	if err != nil {
		if !errors.Is(err, identity.ErrNotEnrolled) {
			a.log.Error("an error occured while loading", "error", err)
			os.Exit(1)
		}

		if enrollmentToken == nil || *enrollmentToken == "" {
			a.log.Error("client is not enrolled but a token wasn't provided")
			os.Exit(1)
		}

		csrPEM, err := a.id.BeginEnrollment()
		if err != nil {
			a.log.Error("begin enrollment failed", "error", err)
			os.Exit(1)
		}

		data, err := transport.SendCSR(ctx, csrPEM, *enrollmentToken)
		if err != nil {
			a.log.Error("sending csr failed", "message", err)
			os.Exit(1)
		}

		a.id.CompleteEnrollment(data)
	}
}
