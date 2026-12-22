package policies

import (
	"context"
	"encoding/json/jsontext"
	"strings"
	"testing"
	"uuid"
)

const panicPolicy PolicyKind = "Panic"
const unknownPolicy PolicyKind = "Unknown"

type PanicHandler struct {
	blocking bool
}

func (p *PanicHandler) Kind() PolicyKind {
	return panicPolicy
}

func (p *PanicHandler) Blocking() bool {
	return p.blocking
}

func (p *PanicHandler) Apply(ctx context.Context, envelope Envelope) ExecutionResult {
	panic("panic")
}

func TestHandlerPanicRecovery(t *testing.T) {
	orchestrator := NewOrchestrator(&PanicHandler{
		blocking: true,
	})

	envelope := Envelope{
		ID:      uuid.New(),
		Kind:    panicPolicy,
		Version: 1,
		Spec:    make(jsontext.Value, 0),
	}

	result := orchestrator.ApplyPolicies(context.Background(), []Envelope{envelope})

	if len(result) != 1 {
		t.Fatalf("expected 1 result, got %d", len(result))
	}

	if r := recover(); r != nil {
		t.Fatal("expected to recover from panic")
	}

	got := result[0]

	if got.PolicyID != envelope.ID {
		t.Fatalf("uuid does not match")
	}

	if got.Applied {
		t.Fatalf("handler should not report that it applied the policy")
	}

	if !strings.Contains(got.AdditionalInfo, "handler panicked") {
		t.Fatalf("handler should have recorded the panic")
	}
}

func TestUnknownHandler(t *testing.T) {
	orchestrator := NewOrchestrator(&PanicHandler{})

	envelope := Envelope{
		ID:      uuid.New(),
		Kind:    unknownPolicy,
		Version: 1,
		Spec:    make(jsontext.Value, 0),
	}

	results := orchestrator.ApplyPolicies(context.Background(), []Envelope{envelope})

	if len(results) != 1 {
		t.Fatalf("expected 1 result, got %d", len(results))
	}

	got := results[0]
	if got.PolicyID != envelope.ID {
		t.Fatalf("uuid does not match")
	}
	if got.Applied {
		t.Fatalf("handler should not report that it applied the policy")
	}

	if !strings.Contains(got.AdditionalInfo, "no handler was found") {
		t.Fatalf("expected additional info to contain not found got: %s", got.AdditionalInfo)

	}

}
