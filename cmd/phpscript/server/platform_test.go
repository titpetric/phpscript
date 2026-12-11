package server_test

import (
	"testing"

	pkg "github.com/titpetric/phpscript/cmd/phpscript/server"
)

func TestTelemetryModule(t *testing.T) {
	t.Parallel()
	var recorder *pkg.TelemetryModule
	if _, ok := any(recorder).(pkg.LifecycleModule); !ok {
		t.Error("the recorder is not a lifecycle module")
	}
}
