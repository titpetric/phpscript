package runner_test

import (
	"errors"
	"io"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/titpetric/phpscript/model"
	rt "github.com/titpetric/phpscript/runner"
)

func TestIncludeFunc(t *testing.T) {
	t.Parallel()
	var out strings.Builder
	r := mustNew(t, &out, rt.Options{})

	included, err := r.Load(`<?php echo "included";`)
	if err != nil {
		t.Fatal(err)
	}

	var asked []string
	resolver := rt.IncludeFunc(func(path string) (*model.Program, error) {
		asked = append(asked, path)
		if path == "missing.php" {
			return nil, errors.New("the host has no such file")
		}
		return included, nil
	})
	r.SetIncludeResolver(resolver)

	program, err := r.Load(`<?php include "lib.php"; echo "after";`)
	if err != nil {
		t.Fatal(err)
	}
	if err := r.Run(program); err != nil {
		t.Fatalf("run: %v", err)
	}
	if got := out.String(); got != "includedafter" {
		t.Errorf("output = %q, want %q", got, "includedafter")
	}
	if len(asked) != 1 || asked[0] != "lib.php" {
		t.Errorf("the resolver received %v, want the one path the script named", asked)
	}

	out.Reset()
	failing, err := r.Load(`<?php require "missing.php"; echo "unreached";`)
	if err != nil {
		t.Fatal(err)
	}
	if err := r.Run(failing); err == nil {
		t.Error("a require the resolver refused did not fail the program")
	}
	if got := out.String(); strings.Contains(got, "unreached") {
		t.Errorf("the program continued past a failed require: %q", got)
	}
}

func TestRuntime_RegisterInclude(t *testing.T) {
	t.Parallel()
	var out strings.Builder
	r := mustNew(t, &out, rt.Options{RootFS: fstest.MapFS{
		"vendor/autoload.php": &fstest.MapFile{Data: []byte(`<?php echo "the file ran";`)},
	}})

	calls := 0
	r.RegisterInclude("vendor/autoload.php", func() (any, error) {
		calls++
		return nil, nil
	})

	program, err := r.Load(`<?php require "vendor/autoload.php"; echo "after";`)
	if err != nil {
		t.Fatal(err)
	}
	if err := r.Run(program); err != nil {
		t.Fatalf("run: %v", err)
	}
	if calls != 1 {
		t.Errorf("the hook ran %d times, want once", calls)
	}
	if got := out.String(); got != "after" {
		t.Errorf("output = %q, want the file not to have been parsed", got)
	}

	out.Reset()
	same, err := r.Load(`<?php require "./vendor/autoload.php";`)
	if err != nil {
		t.Fatal(err)
	}
	if err := r.Run(same); err != nil {
		t.Fatalf("run: %v", err)
	}
	if calls != 2 {
		t.Errorf("the hook ran %d times, want the second spelling to reach it", calls)
	}

	r.RegisterInclude("broken.php", func() (any, error) {
		return nil, errors.New("the host cannot build this one")
	})
	broken, err := r.Load(`<?php require "broken.php"; echo "unreached";`)
	if err != nil {
		t.Fatal(err)
	}
	if err := r.Run(broken); err == nil {
		t.Error("a hook reporting an error did not fail the program")
	}
}

func TestRuntime_SPLAutoload(t *testing.T) {
	t.Parallel()
	r := mustNew(t, io.Discard, rt.Options{RootFS: fstest.MapFS{
		"lib/app/orders.php": &fstest.MapFile{Data: []byte(`<?php class Orders { public $name = "orders"; }`)},
		"other/widget.php":   &fstest.MapFile{Data: []byte(`<?php class Widget {}`)},
	}})

	r.SetIncludePath("lib" + string(':') + "other")

	declared := func(name string) bool {
		t.Helper()
		found, err := r.ClassExists(name, false)
		if err != nil {
			t.Fatalf("ClassExists(%s): %v", name, err)
		}
		return found
	}

	if err := r.SPLAutoload(`\App\Orders`); err != nil {
		t.Fatalf("SPLAutoload: %v", err)
	}
	if !declared("Orders") {
		t.Error("the class the included file declares is not defined")
	}

	if err := r.SPLAutoload("Widget"); err != nil {
		t.Fatalf("SPLAutoload(Widget): %v", err)
	}
	if !declared("Widget") {
		t.Error("a class under the second include_path entry was not found")
	}

	if err := r.SPLAutoload("Absent"); err != nil {
		t.Errorf("SPLAutoload of a class nothing declares = %v, want nil", err)
	}
	if declared("Absent") {
		t.Error("a class nothing declares is defined")
	}
}

func TestRuntime_UnregisterAutoloader(t *testing.T) {
	t.Parallel()
	r := mustNew(t, io.Discard, rt.Options{})

	object := model.NewObject(&model.Class{Name: "Loader"})
	method := func() *model.Array {
		pair := model.NewArray()
		pair.Append(object)
		pair.Append("loadClass")
		return pair
	}

	r.RegisterAutoloader("spl_autoload", false)
	r.RegisterAutoloader(method(), false)

	if !r.UnregisterAutoloader(method()) {
		t.Error("a method loader was not matched by the object and method it names")
	}
	if r.UnregisterAutoloader(method()) {
		t.Error("the method loader was removed twice")
	}

	if !r.UnregisterAutoloader("spl_autoload") {
		t.Error("a named loader was not matched by its name")
	}
	if r.UnregisterAutoloader("spl_autoload") {
		t.Error("the named loader was removed twice")
	}
	if r.UnregisterAutoloader("never_registered") {
		t.Error("a loader nothing registered was reported removed")
	}
}
