package runner

import (
	"context"
)

// ContextState holds the lifecycle context fields a request restores when it ends.
type ContextState struct {
	host       context.Context
	client     context.Context
	clientDone <-chan struct{}
	ctx        context.Context
	ctxDone    <-chan struct{}
	stopCtx    context.CancelFunc
	watching   bool
}
