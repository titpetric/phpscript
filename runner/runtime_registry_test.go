package runner

import (
	"errors"
	"fmt"
	"io"
	"slices"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/titpetric/phpscript/model"
)

// TestRuntimeSymbolTables covers the introspection functions' output. Each
// returns a sorted snapshot: php guarantees no order. A diagnostic that varies
// per run defeats a diff.
func TestRuntimeSymbolTables(t *testing.T) {
	t.Parallel()
	rt := mustNew(t, io.Discard, Options{})
	rt.RegisterFunc("host_shim", func(args ...any) any { return nil })
	rt.RegisterConstructor("Storage", func() any { return nil })

	program, err := rt.Load(`<?php
interface Greets { public function hello(); }
class Site { public function hello() { return "hei"; } }
function declared_in_php() { return 1; }
`)
	if err != nil {
		t.Fatal(err)
	}
	if err := rt.Run(program); err != nil {
		t.Fatal(err)
	}

	internal, user := rt.DefinedFunctions()
	if !slices.Contains(internal, "host_shim") {
		t.Errorf("DefinedFunctions internal = %v, want the registered shim among them", internal)
	}
	if !slices.Contains(user, "declared_in_php") {
		t.Errorf("DefinedFunctions user = %v, want the php declaration among them", user)
	}
	if slices.Contains(internal, "declared_in_php") {
		t.Error("a php declaration is reported as internal")
	}
	if !slices.IsSorted(internal) || !slices.IsSorted(user) {
		t.Error("DefinedFunctions answered an unsorted snapshot")
	}

	classes := rt.DeclaredClasses()
	for _, want := range []string{"Site", "Storage", "stdClass"} {
		if !slices.Contains(classes, want) {
			t.Errorf("DeclaredClasses = %v, want %s among them", classes, want)
		}
	}
	if !slices.IsSorted(classes) {
		t.Error("DeclaredClasses answered an unsorted snapshot")
	}

	if _, ok := rt.LookupFunc("host_shim"); !ok {
		t.Error("LookupFunc did not find the registered shim")
	}
	if _, ok := rt.LookupFunc("nothing_registered_this"); ok {
		t.Error("LookupFunc found a name nothing registered")
	}
	if _, ok := rt.LookupConstructor("Storage"); !ok {
		t.Error("LookupConstructor did not find the registered constructor")
	}
	if _, ok := rt.LookupConstructor("Site"); ok {
		t.Error("LookupConstructor found a php class, which has no Go constructor")
	}

	// Method lookup follows php's case-insensitive rule. It answers only for an
	// interpreted class: a caller reflects over the host-backed class itself.
	if !rt.MethodExists("Site", "HELLO") {
		t.Error("MethodExists is case-sensitive, want php's case-insensitive lookup")
	}
	if rt.MethodExists("Site", "absent") || rt.MethodExists("Storage", "Get") {
		t.Error("MethodExists answered for a method the class does not declare")
	}

	declared, err := rt.InterfaceExists("Greets", false)
	if err != nil {
		t.Fatal(err)
	}
	if !declared {
		t.Error("InterfaceExists did not find a declared interface")
	}
	absent, err := rt.InterfaceExists("Absent", false)
	if err != nil {
		t.Fatal(err)
	}
	if absent {
		t.Error("InterfaceExists found an interface nothing declares")
	}
}

// TestRuntime_SetConst covers a constant registered from Go, which is visible in
// all scopes the way define() is, unlike a global, which php confines to global
// scope.
func TestRuntime_SetConst(t *testing.T) {
	t.Parallel()
	var out strings.Builder
	rt := mustNew(t, &out, Options{})
	rt.SetConst("HOST_NAME", "phpscript")

	if value, defined := rt.Const("HOST_NAME"); !defined || value != "phpscript" {
		t.Fatalf("Const(HOST_NAME) = %v, %v, want the registered value", value, defined)
	}

	program, err := rt.Load(`<?php function inside() { echo HOST_NAME; } inside();`)
	if err != nil {
		t.Fatal(err)
	}
	if err := rt.Run(program); err != nil {
		t.Fatal(err)
	}
	if got := out.String(); got != "phpscript" {
		t.Errorf("output = %q, want the constant read inside a function", got)
	}

	// A second registration replaces the value, the call a host swapping one
	// between programs makes.
	rt.SetConst("HOST_NAME", "replaced")
	if value, _ := rt.Const("HOST_NAME"); value != "replaced" {
		t.Errorf("Const(HOST_NAME) = %v after a second SetConst, want the new value", value)
	}
}

// TestRuntime_RegisterShutdown covers the callbacks php runs at the end of a
// program, in registration order. A registered flush reaches the output of a
// script that already finished. The run consumes every callback; the next
// program on a pooled runtime does not run the previous one's.
func TestRuntime_RegisterShutdown(t *testing.T) {
	t.Parallel()
	var out strings.Builder
	rt := mustNew(t, &out, Options{})

	var ran []string
	rt.RegisterShutdown(func() any { ran = append(ran, "first"); return nil })
	rt.RegisterShutdown(func() any { ran = append(ran, "second"); return nil })

	program, err := rt.Load(`<?php echo "ran";`)
	if err != nil {
		t.Fatal(err)
	}
	if err := rt.Run(program); err != nil {
		t.Fatalf("run: %v", err)
	}
	if got := strings.Join(ran, ","); got != "first,second" {
		t.Errorf("the callbacks ran %q, want them in registration order", got)
	}
	if got := out.String(); got != "ran" {
		t.Errorf("output = %q, want the program's own text", got)
	}

	ran = nil
	if err := rt.Run(program); err != nil {
		t.Fatalf("second run: %v", err)
	}
	if len(ran) != 0 {
		t.Errorf("the callbacks ran again on the next program: %v", ran)
	}

	// An error a callback reports reaches the host. A shutdown that could not
	// finish is an unfinished run.
	rt.RegisterShutdown(func() (any, error) { return nil, errors.New("the flush failed") })
	if err := rt.Run(program); err == nil {
		t.Error("a failing shutdown callback did not reach the host")
	}
}

// TestRuntime_PutEnv covers the copy-on-write over the frozen environment:
// a write never lands in the snapshot FreezeStdlib took. A reset restores the
// snapshot whole.
func TestRuntime_PutEnv(t *testing.T) {
	rt := mustNew(t, io.Discard, Options{Env: []string{"KEPT=host"}})
	rt.FreezeStdlib()

	rt.PutEnv("ADDED", "x")
	if rt.Env["ADDED"] != "x" || rt.Env["KEPT"] != "host" {
		t.Fatalf("after PutEnv, Env = %v", rt.Env)
	}
	rt.UnsetEnv("KEPT")
	if _, ok := rt.Env["KEPT"]; ok {
		t.Fatal("UnsetEnv left the variable in place")
	}

	rt.ResetSession(io.Discard, nil)
	if _, ok := rt.Env["ADDED"]; ok {
		t.Fatal("a PutEnv write survived the reset")
	}
	if rt.Env["KEPT"] != "host" {
		t.Fatal("the reset did not restore the frozen environment")
	}
}

// TestRuntime_OnReset covers the reset hooks: each registered hook runs once
// per reset. A binding's own state leaves with the program's.
func TestRuntime_OnReset(t *testing.T) {
	rt := mustNew(t, io.Discard, Options{})
	var calls int
	rt.OnReset(func() { calls++ })
	rt.ResetSession(io.Discard, nil)
	if calls != 1 {
		t.Fatalf("the reset ran the hook %d times, want 1", calls)
	}
}

// TestClassExistsRunsPrelude covers a host checking a class the include file
// declares: the autoloading call runs the prelude, the plain one does not.
func TestClassExistsRunsPrelude(t *testing.T) {
	files := fstest.MapFS{"bootstrap.php": {Data: []byte("<?php\nclass Booted {}\n")}}
	rt := mustNew(t, io.Discard, Options{RootFS: files, Include: "bootstrap.php"})
	if ok, err := rt.ClassExists("Booted", false); err != nil || ok {
		t.Fatalf("ClassExists(Booted, false) = %v, %v, want false", ok, err)
	}
	if ok, err := rt.ClassExists("Booted", true); err != nil || !ok {
		t.Fatalf("ClassExists(Booted, true) = %v, %v, want the prelude class", ok, err)
	}
}

// BenchmarkLookupConstructorMiss prices a `new` on a declared class against a
// table holding a thousand host constructors: the constructor table misses and
// the folded index answers. The cost is a map access, with no scan.
func BenchmarkLookupConstructorMiss(b *testing.B) {
	rt := mustNew(b, io.Discard, Options{})
	for i := 0; i < 1000; i++ {
		rt.RegisterConstructor(fmt.Sprintf("Host%d", i), func() any { return nil })
	}
	rt.RegisterClass(&model.Class{Name: "Circle"})
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if _, ok := rt.lookupConstructor("Circle"); ok {
			b.Fatal("Circle resolved as a host constructor")
		}
		if _, ok := rt.lookupClass("Circle"); !ok {
			b.Fatal("Circle did not resolve")
		}
	}
}
