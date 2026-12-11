package ps_test

import (
	"context"
	"io"
	"testing"

	"github.com/titpetric/phpscript/internal/testutil"
	"github.com/titpetric/phpscript/runner"
	"github.com/titpetric/phpscript/stdlib"
	pkg "github.com/titpetric/phpscript/stdlib/ps"
)

func TestRegisterDatabase(t *testing.T) {
	t.Parallel()
	rt := testutil.Runtime(t, io.Discard, runner.Options{Database: pkg.New(nil)})
	pkg.RegisterDatabase(rt)

	for _, name := range []string{"Database", "Database\\Migrate"} {
		if _, ok := rt.LookupConstructor(name); !ok {
			t.Errorf("new %s resolves to nothing after Register", name)
		}
	}
	for _, name := range []string{"Database::connections", "Database::register"} {
		if _, ok := rt.LookupFunc(name); !ok {
			t.Errorf("%s() resolves to nothing after Register", name)
		}
	}
}

func TestRegisterConnections(t *testing.T) {
	t.Parallel()
	rt := testutil.Runtime(t, io.Discard, runner.Options{Database: pkg.New(nil)})
	pkg.RegisterConnections(rt)

	if list := connectionsOf(t, rt); len(list) != 1 || list[0] != "default" {
		t.Fatalf("Database::connections() = %v, want the built-in default alone", list)
	}

	register, ok := rt.LookupFunc("Database::register")
	if !ok {
		t.Fatal("Database::register() resolves to nothing")
	}
	added, err := register.(func(string, string) (bool, error))("Shop", "sqlite://:memory:")
	if err != nil {
		t.Fatalf("Database::register(Shop): %v", err)
	}
	if !added {
		t.Error("Database::register() returned false for a name it accepted")
	}

	if list := connectionsOf(t, rt); len(list) != 2 || list[0] != "default" || list[1] != "shop" {
		t.Errorf("Database::connections() = %v, want default and shop", list)
	}
}

func connectionsOf(t *testing.T, rt *runner.Runtime) []string {
	t.Helper()

	connections, ok := rt.LookupFunc("Database::connections")
	if !ok {
		t.Fatal("Database::connections() resolves to nothing")
	}
	list, err := connections.(func() ([]string, error))()
	if err != nil {
		t.Fatalf("Database::connections(): %v", err)
	}
	return list
}

func TestConnect(t *testing.T) {
	t.Parallel()
	rt := testutil.Runtime(t, io.Discard, runner.Options{Database: pkg.New(nil)})
	if _, err := pkg.Connect(rt, context.Background(), "nope"); err == nil {
		t.Fatal("Connect opened a connection nobody registered")
	}
}

func TestDatabaseBindingsAreContributed(t *testing.T) {
	t.Parallel()
	rt := testutil.Runtime(t, io.Discard, runner.Options{})
	stdlib.Register(rt)

	for _, name := range []string{"Database", "Database\\Migrate"} {
		if _, ok := rt.LookupConstructor(name); !ok {
			t.Errorf("new %s resolves to nothing on a runtime stdlib.Register set up", name)
		}
	}
	for _, name := range []string{"Database::connections", "Database::register"} {
		if _, ok := rt.LookupFunc(name); !ok {
			t.Errorf("%s() resolves to nothing on a runtime stdlib.Register set up", name)
		}
	}
}
