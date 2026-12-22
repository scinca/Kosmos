package application

import (
	"context"
	"errors"
	"testing"

	"github.com/scinca/Kosmos/agent/internal/shared/logger"
)

func TestEnrollment_WithoutToken(t *testing.T) {
	app := Application{
		log: logger.NewModuleLogger("application test"),
	}
	err := app.loadIdentity(context.Background(), t.TempDir())

	if !errors.Is(err, ErrEnrollmentImpossible) {
		t.Fatalf("expected ErrEnrollmentImpossible: got: %v", err)
	}
}
