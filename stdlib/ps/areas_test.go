package ps_test

import (
	"io"
	"testing"

	"github.com/titpetric/phpscript/internal/testutil"
	"github.com/titpetric/phpscript/runner"
	"github.com/titpetric/phpscript/stdlib/ps"
)

func TestAreas(t *testing.T) {
	t.Parallel()
	if len(ps.Areas) == 0 {
		t.Fatal("Areas holds no area")
	}
	for _, area := range ps.Areas {
		if area.Name == "" || area.Installer == nil {
			t.Errorf("area %+v names no installer", area)
		}
	}
}

func TestInitContributesEveryInstaller(t *testing.T) {
	t.Parallel()
	rt := testutil.Runtime(t, io.Discard, runner.Options{})
	for _, install := range runner.BindingsFor(runner.ProfileSecure) {
		install(rt)
	}

	for _, test := range []struct {
		installer string
		name      string
	}{
		{installer: "RegisterAuth", name: "password_hash"},
		{installer: "RegisterRandom", name: "random_bytes"},
		{installer: "RegisterHash", name: "hash"},
		{installer: "RegisterIdentifiers", name: "ulid"},
	} {
		t.Run(test.installer, func(t *testing.T) {
			if _, ok := rt.LookupFunc(test.name); !ok {
				t.Errorf("%s() is undefined, so %s was not contributed", test.name, test.installer)
			}
		})
	}
}
