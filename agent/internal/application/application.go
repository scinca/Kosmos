package application

import (
	"context"
	"errors"
	"flag"
	"log/slog"
	"time"

	"github.com/godbus/dbus/v5"
	"github.com/scinca/Kosmos/agent/internal/identity"
	"github.com/scinca/Kosmos/agent/internal/policies"
	"github.com/scinca/Kosmos/agent/internal/shared/logger"
	"github.com/scinca/Kosmos/agent/internal/transport"
	"github.com/scinca/Kosmos/agent/internal/version"
)

var enrollmentToken = flag.String("token", "", "A token it will only be used for enrollment")
var ErrEnrollmentImpossible = errors.New("enrollment impossible")

// Application is the central struct that contains all the "fields" that need to persist throughout the applications lifetime
type Application struct {
	log *slog.Logger
	cl  *transport.ApiClient
	id  *identity.Identity
	or  *policies.Orchestrator
	bus *dbus.Conn
}

func New(ctx context.Context, dir string) (*Application, error) {
	app := &Application{
		log: logger.NewModuleLogger("application"),
		or:  policies.NewOrchestrator(nil, nil, nil),
	}
	app.log.Info("starting", "version", version.Version)

	if err := app.loadIdentity(ctx, dir); err != nil {
		return app, err
	}

	app.cl = transport.New(app.id, "http://localhost:3000")
	return app, nil
}

// Start runs the application loop.
// Start is the last function called in main and nothing is after it so its return value is os.Exit(int)
func (a *Application) Start(ctx context.Context) int {
	conn, err := dbus.ConnectSessionBus() // System Bus
	if err != nil {
		a.log.Error("failed to connect to session bus", "error", err)
		return 1
	}

	a.bus = conn
	defer func() {
		if errC := a.bus.Close(); errC != nil {
			a.log.Error("failed to close bus", "error", err)
		}
	}()

	a.runCycle(ctx)

	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			a.log.Info("shutting down")
			return 1
		case <-ticker.C:
			a.runCycle(ctx)
		}
	}
}

func (a *Application) runCycle(ctx context.Context) {
	a.log.Info("running cycle")
	// GET new policies.
	results := a.or.ApplyPolicies(ctx, nil) // envelopes
	a.log.Info("results of applied policies", "results", results)
}

func (a *Application) loadIdentity(ctx context.Context, d string) error {
	id, err := identity.Load(d)
	a.id = id
	if err == nil {
		return nil
	}

	if !errors.Is(err, identity.ErrNotEnrolled) {
		a.log.Error("an error occurred while loading", "error", err)
		return err
	}

	if enrollmentToken == nil || *enrollmentToken == "" {
		a.log.Error("client is not enrolled but a token wasn't provided")
		return ErrEnrollmentImpossible
	}

	csrDer, err := a.id.BeginEnrollment()
	if err != nil {
		a.log.Error("begin enrollment failed", "error", err)
		return err
	}

	data, err := transport.SendCSR(ctx, "localhost:3000", csrDer, *enrollmentToken)
	if err != nil {
		a.log.Error("sending csr failed", "message", err)
		return err
	}

	if err := a.id.CompleteEnrollment(data); err != nil {
		a.log.Error("complete enrollment failed", "error", err)
		return err
	}

	return nil
}
