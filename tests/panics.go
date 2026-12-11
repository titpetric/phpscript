package tests

// Host bindings that panic, used to pin the panic boundary in invokeAny.
//
// A panic raised inside a registered Go function must surface as a catchable
// PHP exception, not unwind the VM. invokeAny has two dispatch paths. Only one
// of them is reflective. Both need a binding here: a signature the fast type
// switch recognises, plus a signature that falls through to reflect.Value.Call.

func hostPanicFast(v any) any {
	panic("fast path exploded")
}

func hostPanicReflect(v any) (any, error) {
	panic("reflect path exploded")
}

func registerPanicBindings(rt registrar) {
	rt.RegisterFunc("host_panic_fast", hostPanicFast)
	rt.RegisterFunc("host_panic_reflect", hostPanicReflect)
}
