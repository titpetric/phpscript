package server_test

import (
	"testing"

	pkg "github.com/titpetric/phpscript/cmd/phpscript/server"
)

// TestTelemetryModule states the recorder's role: a module the platform mounts
// like the rest. The interpreter observes onto the trace it started, and
// setup holds that trace as a single trace.
func TestTelemetryModule(t *testing.T) {
	t.Parallel()
	var recorder *pkg.TelemetryModule
	if _, ok := any(recorder).(pkg.LifecycleModule); !ok {
		t.Error("the recorder is not a lifecycle module")
	}
}
