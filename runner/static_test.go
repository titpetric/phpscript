package runner_test

import (
	"testing"
)

// TestStatic covers a class's static properties and the `static $x` statement:
// the storage is shared by every instance and call, an undeclared property
// reads as null, and an initializer runs only once.
func TestStatic(t *testing.T) {
	t.Parallel()

	t.Run("properties", func(t *testing.T) {
		out, err := runGlobals(t, nil, `<?php
class Loader { public static $registered = 0; }
echo Loader::$registered;
Loader::$registered = 3;
echo Loader::$registered;
echo Loader::$absent === null ? "null" : "set";
`)
		if err != nil {
			t.Fatalf("run: %v", err)
		}
		if want := "03null"; out != want {
			t.Errorf("output = %q, want %q", out, want)
		}
	})

	t.Run("self and static", func(t *testing.T) {
		out, err := runGlobals(t, nil, `<?php
class Store {
	const NAME = "store";
	public $label = self::NAME;
	public static function staticName() { return static::NAME; }
}
$s = new Store;
echo $s->label, "|", Store::staticName();
`)
		if err != nil {
			t.Fatalf("run: %v", err)
		}
		if want := "store|store"; out != want {
			t.Errorf("output = %q, want %q", out, want)
		}
	})

	t.Run("static var", func(t *testing.T) {
		out, err := runGlobals(t, nil, `<?php
function counter() { static $count = 0; $count++; return $count; }
echo counter(), counter(), counter();
`)
		if err != nil {
			t.Fatalf("run: %v", err)
		}
		if want := "123"; out != want {
			t.Errorf("output = %q, want %q", out, want)
		}
	})
}
