package policies

import (
	"context"
	"log/slog"
	"sync"
	"time"

	"github.com/scinca/Kosmos/agent/internal/logger"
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

	var wg sync.WaitGroup
	for idx, e := range envelopes {
		handler, ok := o.handlers[e.Kind]
		if !ok {
			results[idx] = HandlerNotFound(&e)
			continue
		}

		timeOut := 60 * time.Second
		if handler.Blocking() {
			timeOut = 5 * time.Minute
		}

		if handler.Blocking() {
			wg.Go(func() {
				tctx, cancel := context.WithTimeout(ctx, timeOut)
				defer cancel()
				o.log.Info("applying policy", "policy", e)
				results[idx] = handler.Apply(tctx, e)
			})
		}

	}

	return results
}
