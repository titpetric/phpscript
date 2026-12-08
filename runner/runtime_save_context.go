package runner

// SaveContext answers the lifecycle state SetContext installs over.
func (rt *Runtime) SaveContext() ContextState {
	return ContextState{
		host:       rt.host,
		client:     rt.client,
		clientDone: rt.clientDone,
		ctx:        rt.ctx,
		ctxDone:    rt.ctxDone,
		stopCtx:    rt.stopCtx,
		watching:   rt.watching,
	}
}
