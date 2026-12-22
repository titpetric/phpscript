package ps_test

import (
	"bytes"
	"context"
	"testing"

	"github.com/titpetric/phpscript/flatstack"
	"github.com/titpetric/phpscript/internal/testutil"
	"github.com/titpetric/phpscript/parser"
	"github.com/titpetric/phpscript/runner"
	"github.com/titpetric/phpscript/stdlib"
	core "github.com/titpetric/phpscript/stdlib/ps"
)

func TestAPCu(t *testing.T) {
	t.Parallel()
	got := runPHP(t, `<?php
var_dump(apcu_enabled());
var_dump(apcu_store("answer", 42), apcu_fetch("answer"));
var_dump(apcu_fetch("missing"));
var_dump(apcu_exists("answer"), apcu_exists("missing"));
var_dump(apcu_add("answer", 1), apcu_add("other", 1), apcu_fetch("other"));
apcu_store(["x" => "one", "y" => [1, 2]]);
var_dump(apcu_fetch("y"));
var_dump(apcu_fetch(["answer", "x", "missing"]));
var_dump(apcu_exists(["answer", "missing", "x"]));
var_dump(apcu_inc("counter"), apcu_inc("counter"), apcu_dec("counter", 2));
var_dump(apcu_store("not-int", "text"), apcu_inc("not-int"));
var_dump(apcu_cas("counter", 0, 10), apcu_cas("counter", 0, 20), apcu_fetch("counter"));
var_dump(apcu_delete("answer"), apcu_delete("missing"), apcu_delete(["x", "missing"]));
var_dump(apcu_entry("lazy", function ($key) { return "gen:" . $key; }));
var_dump(apcu_entry("lazy", function ($key) { return "again"; }));
var_dump(apcu_clear_cache(), apcu_exists("lazy"));
var_dump(apcu_cache_info()["num_entries"], apcu_key_info("missing"));
`)
	want := "bool(true)\nbool(true)\nint(42)\nbool(false)\nbool(true)\nbool(false)\n" +
		"bool(false)\nbool(true)\nint(1)\narray(2) {\n  [0]=>\n  int(1)\n  [1]=>\n  int(2)\n}\n" +
		"array(2) {\n  [\"answer\"]=>\n  int(42)\n  [\"x\"]=>\n  string(3) \"one\"\n}\n" +
		"array(2) {\n  [\"answer\"]=>\n  bool(true)\n  [\"x\"]=>\n  bool(true)\n}\n" +
		"int(1)\nint(2)\nint(0)\nbool(true)\nbool(false)\n" +
		"bool(true)\nbool(false)\nint(10)\n" +
		"bool(true)\nbool(false)\narray(1) {\n  [0]=>\n  string(7) \"missing\"\n}\n" +
		"string(8) \"gen:lazy\"\nstring(8) \"gen:lazy\"\n" +
		"bool(true)\nbool(false)\nint(0)\nNULL\n"
	if got != want {
		t.Errorf("apcu = %q, want %q", got, want)
	}
}

func TestAPCuSharedStoreAcrossRequests(t *testing.T) {
	t.Parallel()
	store := core.NewSharedMemory()
	runRequest := func(src string) string {
		t.Helper()
		prog, err := parser.Parse(src)
		if err != nil {
			t.Fatalf("Parse error: %v", err)
		}
		buf := new(bytes.Buffer)
		rt := testutil.FlatRuntime(t, buf, flatstack.Options{})
		rt.SetContext(core.SharedMemoryContext(context.Background(), store))
		stdlib.Register(rt)
		if err := rt.Run(prog); err != nil {
			t.Fatalf("Run error: %v", err)
		}
		return buf.String()
	}

	if got := runRequest(`<?php apcu_store("shared", "yes"); echo apcu_fetch("shared");`); got != "yes" {
		t.Fatalf("first request got %q, want %q", got, "yes")
	}
	if got := runRequest(`<?php echo apcu_fetch("shared");`); got != "yes" {
		t.Errorf("second request got %q, want %q", got, "yes")
	}
}

func TestAPCuDefaultStorePersistsOnRuntime(t *testing.T) {
	t.Parallel()
	var out bytes.Buffer
	rt := testutil.Runtime(t, &out, runner.Options{})
	stdlib.Register(rt)
	for _, src := range []string{
		`<?php apcu_store("remembered", 7);`,
		`<?php echo apcu_fetch("remembered");`,
	} {
		prog, err := parser.Parse(src)
		if err != nil {
			t.Fatalf("parse: %v", err)
		}
		if err := rt.Run(prog); err != nil {
			t.Fatalf("run: %v", err)
		}
	}
	if got := out.String(); got != "7" {
		t.Errorf("second run read %q, want %q", got, "7")
	}
}
