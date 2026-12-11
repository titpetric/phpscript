package ps_test

import (
	"strings"
	"testing"

	"github.com/titpetric/phpscript/internal/testutil"
	"github.com/titpetric/phpscript/parser"
	"github.com/titpetric/phpscript/runner"
	span "github.com/titpetric/phpscript/stdlib/ps"
)

func TestRegisterSpan(t *testing.T) {
	t.Parallel()
	rt := testutil.Runtime(t, &strings.Builder{}, runner.Options{})
	if rt.FunctionExists("start_span") {
		t.Fatal("a bare runtime answers for start_span before anything registered it")
	}

	span.RegisterSpan(rt)
	if !rt.FunctionExists("start_span") {
		t.Error("start_span does not resolve after Register")
	}
}

func TestRegisterWithoutTrace(t *testing.T) {
	t.Parallel()
	program, err := parser.Parse(`<?php
$span = start_span("getUser", "database");
$span->set_attribute("user_id", 42);
$span->end();
echo "ran";`)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}

	var out strings.Builder
	rt := testutil.Runtime(t, &out, runner.Options{})
	span.RegisterSpan(rt)
	if err := rt.Run(program); err != nil {
		t.Fatalf("run: %v", err)
	}
	if got := out.String(); got != "ran" {
		t.Errorf("output = %q, want %q", got, "ran")
	}
}
