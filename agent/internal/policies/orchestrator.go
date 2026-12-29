package policies

import (
	"context"
	"fmt"
	"log/slog"
	"runtime/debug"
	"time"
	"uuid"

	"github.com/scinca/Kosmos/agent/internal/logger"
	"golang.org/x/sync/errgroup"
)

type Orchestrator struct {
	handlers map[PolicyKind]Handler
	log      *slog.Logger
}

type Handler interface {
	Kind() PolicyKind
	Blocking() bool // indicates that a policy handler can block for a significant amount of time (e.g. multiple gigabytes of package updates)
	Apply(context.Context, Envelope) ExecutionResult
}

type ExecutionResult struct {
	PolicyID       uuid.UUID
	Applied        bool
	AdditionalInfo string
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

// ApplyPolicies applies all policies from the server.
// It internally uses a timeout.
func (o *Orchestrator) ApplyPolicies(ctx context.Context, envelopes []Envelope) []ExecutionResult {
	if len(envelopes) == 0 {
		o.log.Info("no envelopes to apply")
		return nil
	}

	results := make([]ExecutionResult, len(envelopes))
	g, groupContext := errgroup.WithContext(ctx)

	g.SetLimit(8)
	for idx, e := range envelopes {
		if err := groupContext.Err(); err != nil {
			break // TODO: check what happens if there is some cancellation and the resulting slots need to be filled with eg: "not attempted"
		}

		handler, ok := o.handlers[e.Kind]
		if !ok {
			results[idx] = ExecutionResult{
				PolicyID:       e.ID,
				Applied:        false,
				AdditionalInfo: fmt.Sprintf("no handler was found for kind: %s", string(e.Kind)),
			}
			continue
		}

		timeOut := 60 * time.Second
		if handler.Blocking() {
			timeOut = 5 * time.Minute
		}

		g.Go(func() error {
			defer func() {
				if r := recover(); r != nil {
					o.log.Error("policy handler panicked", "policy", e.ID, "panic", r, "stack", string(debug.Stack()))
					results[idx] = ExecutionResult{
						PolicyID:       e.ID,
						Applied:        false,
						AdditionalInfo: fmt.Sprintf("handler panicked: %v", r),
					}
				}
			}()

			handlerContext, cancel := context.WithTimeout(groupContext, timeOut)
			defer cancel()
			o.log.Info("applying policy", "policy", e)
			results[idx] = handler.Apply(handlerContext, e)
			return nil
		})
	}
	_ = g.Wait() // errors are in the ExecutionResult
	return results
}
