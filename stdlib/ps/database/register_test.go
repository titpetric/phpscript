package database

import (
	"context"
	"io"
	"testing"

	"github.com/titpetric/phpscript/internal/testutil"
	"github.com/titpetric/phpscript/runner"
)

// TestRegister covers the surface a script reaches once the installer has run:
// the Database class, the Database\Migrate class, and the two connection
// statics. The installer registers each class by the name a script types, and
// the runtime's lookup answers for it.
func TestRegister(t *testing.T) {
	t.Parallel()
	rt := testutil.Runtime(t, io.Discard, runner.Options{Database: New(nil)})
	Register(rt)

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

// TestRegisterConnections covers the two statics an application extends its
// connection set with. Connection names normally come from the environment the
// host started with. An application keeping its connections in a table has
// nowhere else to put the connections. The host builds the provider before the first
// request; putenv writes to the script environment. No provider reads the table.
func TestRegisterConnections(t *testing.T) {
	t.Parallel()
	rt := testutil.Runtime(t, io.Discard, runner.Options{Database: New(nil)})
	RegisterConnections(rt)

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

	// register() lowercases the name on the way in and a script writing "Shop"
	// and one writing "shop" reach one connection. The list comes back sorted.
	// A script can compare it.
	if list := connectionsOf(t, rt); len(list) != 2 || list[0] != "default" || list[1] != "shop" {
		t.Errorf("Database::connections() = %v, want default and shop", list)
	}
}

// TestRegisterMigrate covers the names `Database\Migrate` resolves. It tries
// each name as "<name>:migrate" before the plain "<name>". A deployment can
// point migrations at a user allowed to alter tables, while the script queries
// through a less privileged credential. The project stays the first name the
// script passed, whichever credential answered; a script naming none migrates
// "default".
func TestRegisterMigrate(t *testing.T) {
	t.Parallel()
	provider := New(nil)
	provider.Register("shop", "sqlite://:memory:")
	rt := testutil.Runtime(t, io.Discard, runner.Options{Database: provider})
	RegisterMigrate(rt)

	ctor, ok := rt.LookupConstructor("Database\\Migrate")
	if !ok {
		t.Fatal("new Database\\Migrate resolves to nothing after RegisterMigrate")
	}
	build, ok := ctor.(func(context.Context, ...string) (*DatabaseMigrate, error))
	if !ok {
		t.Fatalf("the registered constructor is %T", ctor)
	}

	named, err := build(t.Context(), "shop")
	if err != nil {
		t.Fatalf("new Database\\Migrate(shop): %v", err)
	}
	if named.project != "shop" {
		t.Errorf("project = %q, want %q", named.project, "shop")
	}
	if named.database == nil {
		t.Error("the handle holds no connection")
	}

	unnamed, err := build(t.Context())
	if err != nil {
		t.Fatalf("new Database\\Migrate(): %v", err)
	}
	if unnamed.project != "default" {
		t.Errorf("project = %q for an unnamed handle, want %q", unnamed.project, "default")
	}
}

// connectionsOf calls the Database::connections static and returns the names
// it listed.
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

// TestConnect covers the exported connect the Database constructor and the
// Runtime\Go\Database\SQL area share: it refuses a name nobody registered.
func TestConnect(t *testing.T) {
	t.Parallel()
	rt := testutil.Runtime(t, io.Discard, runner.Options{Database: New(nil)})
	if _, err := Connect(rt, context.Background(), "nope"); err == nil {
		t.Fatal("Connect opened a connection nobody registered")
	}
}
