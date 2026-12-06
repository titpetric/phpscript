package runner_test

import (
	"errors"
	"fmt"
	"io"
	"slices"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/titpetric/phpscript/model"
	rt "github.com/titpetric/phpscript/runner"
)

// TestRuntimeSymbolTables covers the introspection functions' output. Each
// returns a sorted snapshot: php guarantees no order. A diagnostic that varies
// per run defeats a diff.
func TestRuntimeSymbolTables(t *testing.T) {
	t.Parallel()
	r := mustNew(t, io.Discard, rt.Options{})
	r.RegisterFunc("host_shim", func(args ...any) any { return nil })
	r.RegisterConstructor("Storage", func() any { return nil })

	program, err := r.Load(`<?php
interface Greets { public function hello(); }
class Site { public function hello() { return "hei"; } }
function declared_in_php() { return 1; }
`)
	if err != nil {
		t.Fatal(err)
	}
	if err := r.Run(program); err != nil {
		t.Fatal(err)
	}

	internal, user := r.DefinedFunctions()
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

	classes := r.DeclaredClasses()
	for _, want := range []string{"Site", "Storage", "stdClass"} {
		if !slices.Contains(classes, want) {
			t.Errorf("DeclaredClasses = %v, want %s among them", classes, want)
		}
	}
	if !slices.IsSorted(classes) {
		t.Error("DeclaredClasses answered an unsorted snapshot")
	}

	if _, ok := r.LookupFunc("host_shim"); !ok {
		t.Error("LookupFunc did not find the registered shim")
	}
	if _, ok := r.LookupFunc("nothing_registered_this"); ok {
		t.Error("LookupFunc found a name nothing registered")
	}
	if _, ok := r.LookupConstructor("Storage"); !ok {
		t.Error("LookupConstructor did not find the registered constructor")
	}
	if _, ok := r.LookupConstructor("Site"); ok {
		t.Error("LookupConstructor found a php class, which has no Go constructor")
	}

	// Method lookup follows php's case-insensitive rule. It answers only for an
	// interpreted class: a caller reflects over the host-backed class itself.
	if !r.MethodExists("Site", "HELLO") {
		t.Error("MethodExists is case-sensitive, want php's case-insensitive lookup")
	}
	if r.MethodExists("Site", "absent") || r.MethodExists("Storage", "Get") {
		t.Error("MethodExists answered for a method the class does not declare")
	}

	declared, err := r.InterfaceExists("Greets", false)
	if err != nil {
		t.Fatal(err)
	}
	if !declared {
		t.Error("InterfaceExists did not find a declared interface")
	}
	absent, err := r.InterfaceExists("Absent", false)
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
	r := mustNew(t, &out, rt.Options{})
	r.SetConst("HOST_NAME", "phpscript")

	if value, defined := r.Const("HOST_NAME"); !defined || value != "phpscript" {
		t.Fatalf("Const(HOST_NAME) = %v, %v, want the registered value", value, defined)
	}
	if _, defined := r.DefinedConstants()["HOST_NAME"]; !defined {
		t.Error("DefinedConstants does not list the registered constant")
	}

	program, err := r.Load(`<?php function inside() { echo HOST_NAME; } inside();`)
	if err != nil {
		t.Fatal(err)
	}
	if err := r.Run(program); err != nil {
		t.Fatal(err)
	}
	if got := out.String(); got != "phpscript" {
		t.Errorf("output = %q, want the constant read inside a function", got)
	}

	// A second registration replaces the value, the call a host swapping one
	// between programs makes.
	r.SetConst("HOST_NAME", "replaced")
	if value, _ := r.Const("HOST_NAME"); value != "replaced" {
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
	r := mustNew(t, &out, rt.Options{})

	var ran []string
	r.RegisterShutdown(func() any { ran = append(ran, "first"); return nil })
	r.RegisterShutdown(func() any { ran = append(ran, "second"); return nil })

	program, err := r.Load(`<?php echo "ran";`)
	if err != nil {
		t.Fatal(err)
	}
	if err := r.Run(program); err != nil {
		t.Fatalf("run: %v", err)
	}
	if got := strings.Join(ran, ","); got != "first,second" {
		t.Errorf("the callbacks ran %q, want them in registration order", got)
	}
	if got := out.String(); got != "ran" {
		t.Errorf("output = %q, want the program's own text", got)
	}

	ran = nil
	if err := r.Run(program); err != nil {
		t.Fatalf("second run: %v", err)
	}
	if len(ran) != 0 {
		t.Errorf("the callbacks ran again on the next program: %v", ran)
	}

	// An error a callback reports reaches the host. A shutdown that could not
	// finish is an unfinished run.
	r.RegisterShutdown(func() (any, error) { return nil, errors.New("the flush failed") })
	if err := r.Run(program); err == nil {
		t.Error("a failing shutdown callback did not reach the host")
	}
}

// TestRuntime_PutEnv covers the copy-on-write over the frozen environment:
// a write never lands in the snapshot FreezeStdlib took. A reset restores the
// snapshot whole.
func TestRuntime_PutEnv(t *testing.T) {
	r := mustNew(t, io.Discard, rt.Options{Env: []string{"KEPT=host"}})
	r.FreezeStdlib()

	r.PutEnv("ADDED", "x")
	if r.Env["ADDED"] != "x" || r.Env["KEPT"] != "host" {
		t.Fatalf("after PutEnv, Env = %v", r.Env)
	}
	r.UnsetEnv("KEPT")
	if _, ok := r.Env["KEPT"]; ok {
		t.Fatal("UnsetEnv left the variable in place")
	}

	r.ResetSession(io.Discard, nil)
	if _, ok := r.Env["ADDED"]; ok {
		t.Fatal("a PutEnv write survived the reset")
	}
	if r.Env["KEPT"] != "host" {
		t.Fatal("the reset did not restore the frozen environment")
	}
}

// TestRuntime_OnReset covers the reset hooks: each registered hook runs once
// per reset. A binding's own state leaves with the program's.
func TestRuntime_OnReset(t *testing.T) {
	r := mustNew(t, io.Discard, rt.Options{})
	var calls int
	r.OnReset(func() { calls++ })
	r.ResetSession(io.Discard, nil)
	if calls != 1 {
		t.Fatalf("the reset ran the hook %d times, want 1", calls)
	}
}

// TestClassExistsRunsPrelude covers a host checking a class the include file
// declares: the autoloading call runs the prelude, the plain one does not.
func TestClassExistsRunsPrelude(t *testing.T) {
	files := fstest.MapFS{"bootstrap.php": {Data: []byte("<?php\nclass Booted {}\n")}}
	r := mustNew(t, io.Discard, rt.Options{RootFS: files, Include: "bootstrap.php"})
	if ok, err := r.ClassExists("Booted", false); err != nil || ok {
		t.Fatalf("ClassExists(Booted, false) = %v, %v, want false", ok, err)
	}
	if ok, err := r.ClassExists("Booted", true); err != nil || !ok {
		t.Fatalf("ClassExists(Booted, true) = %v, %v, want the prelude class", ok, err)
	}
}

// BenchmarkLookupConstructorMiss prices a `new` on a declared class against a
// table holding a thousand host constructors: the constructor table misses and
// the folded index answers. The cost is a map access, with no scan.
func BenchmarkLookupConstructorMiss(b *testing.B) {
	r := mustNew(b, io.Discard, rt.Options{})
	for i := 0; i < 1000; i++ {
		r.RegisterConstructor(fmt.Sprintf("Host%d", i), func() any { return nil })
	}
	r.RegisterClass(&model.Class{Name: "Circle"})
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if _, ok := r.LookupConstructor("Circle"); ok {
			b.Fatal("Circle resolved as a host constructor")
		}
		if ok, err := r.ClassExists("Circle", false); err != nil || !ok {
			b.Fatal("Circle did not resolve")
		}
	}
}
