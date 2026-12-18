package policies

import (
	"fmt"
	"uuid"
)

type ExecutionResult struct {
	PolicyID       uuid.UUID
	Applied        bool
	AdditionalInfo string
}

func HandlerNotFound(e *Envelope) ExecutionResult {
	return ExecutionResult{
		PolicyID:       e.ID,
		Applied:        false,
		AdditionalInfo: fmt.Sprintf("no handler was found for kind: %s", string(e.Kind)),
	}
}
