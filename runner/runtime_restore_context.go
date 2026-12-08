package runner

// RestoreContext puts a saved state back and cancels the context the request derived.
func (rt *Runtime) RestoreContext(saved ContextState) {
	// The request's context is a child of the saved one; cancelling it removes the child from the parent's set.
	if saved.ctx != rt.ctx && rt.stopCtx != nil {
		rt.stopCtx()
	}
	rt.host, rt.client = saved.host, saved.client
	rt.clientDone = saved.clientDone
	rt.ctx, rt.ctxDone = saved.ctx, saved.ctxDone
	rt.stopCtx, rt.watching = saved.stopCtx, saved.watching
	rt.refreshDeadlineArmed()
	for _, observer := range rt.observers {
		observer.UpdateStatus(rt.ctx, rt.status)
	}
}
