package policies

import (
	"context"
	"encoding/json/jsontext"
	"errors"
	"fmt"
	"log/slog"
	"sync"
	"time"
	"uuid"

	"github.com/scinca/Kosmos/internal/logger"
)

var ErrNoHandler error = errors.New("no handler found")

type Orchestrator struct {
	handlers map[PolicyKind]Handler
	log      *slog.Logger
}

type Handler interface {
	Kind() PolicyKind
	Blocking() bool // indicates that a policy handler can block for a significant amount of time (e.g. multiple gigabytes of package updates)
	Apply(context.Context, Envelope) ExecutionResult
}

func NewOrchestrator(hs ...Handler) *Orchestrator {
	m := make(map[PolicyKind]Handler, len(hs))
	for _, h := range hs {
		if h == nil {
			continue
		}

		m[h.Kind()] = h
	}

	return &Orchestrator{
		handlers: m,
		log:      logger.NewModuleLogger("orchestrator"),
	}
}

func (o *Orchestrator) ApplyPolicies(ctx context.Context, envelopes []Envelope) []ExecutionResult {
	results := make([]ExecutionResult, len(envelopes))

	var wg sync.WaitGroup
	for idx, e := range envelopes {
		handler, ok := o.handlers[e.Kind]
		if !ok {
			results[idx] = ExecutionResult{
				PolicyID:       e.ID,
				Applied:        false,
				Error:          ErrNoHandler,
				AdditionalInfo: fmt.Sprintf("No handler found for kind: %s", string(e.Kind)),
			}
			continue
		}

		if handler.Blocking() {
			wg.Go(func() {
				tctx, cancel := context.WithTimeout(ctx, 10*time.Second)
				defer cancel()

				results[idx] = handler.Apply(tctx, e)
			})
			continue
		} else {
			results[idx] = handler.Apply(ctx, e)
		}

	}

	return results
}

type ExecutionResult struct {
	PolicyID       uuid.UUID
	Applied        bool
	Error          error
	AdditionalInfo string
}

type PolicyKind string

const (
	PackagePolicy        PolicyKind = "Package"
	AuthenticationPolicy PolicyKind = "Authentication"
	NetworkPolicy        PolicyKind = "Network"
)

// Envelope is what the server sends as JSON
type Envelope struct {
	ID      uuid.UUID      `json:"id"`
	Kind    PolicyKind     `json:"kind"`
	Version int            `json:"version"` // perhaps replace with eg etag or similar
	Spec    jsontext.Value `json:"spec"`
}
