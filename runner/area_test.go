package runner_test

import (
	"sync/atomic"
	"testing"

	rt "github.com/titpetric/phpscript/runner"
)

var installedFields atomic.Bool

func TestAreaFields(t *testing.T) {
	const profile rt.Profile = 1 << 59
	rt.RegisterProfileArea(`Runtime\PS\Test\Fields`, profile, func(*rt.Runtime) { installedFields.Store(true) })

	areas := rt.AreasFor(profile)
	if len(areas) != 1 || areas[0].Name != `Runtime\PS\Test\Fields` || areas[0].Profile != profile {
		t.Fatalf("got %+v", areas)
	}
	areas[0].Install(nil)
	if !installedFields.Load() {
		t.Error("the installer did not run")
	}
}
