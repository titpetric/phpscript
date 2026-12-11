package ps_test

import (
	"strings"
	"testing"

	"github.com/titpetric/phpscript/internal/testutil"
	"github.com/titpetric/phpscript/parser"
	"github.com/titpetric/phpscript/runner"
	info "github.com/titpetric/phpscript/stdlib/ps"
)

func TestRegisterInfo(t *testing.T) {
	t.Parallel()
	program, err := parser.Parse(`<?php phpinfo();`)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}

	var out strings.Builder
	rt := testutil.Runtime(t, &out, runner.Options{SAPI: "cli"})
	if rt.FunctionExists("phpinfo") {
		t.Fatal("a bare runtime answers for phpinfo before anything registered it")
	}

	info.RegisterInfo(rt)
	if !rt.FunctionExists("phpinfo") {
		t.Fatal("phpinfo does not resolve after Register")
	}
	if err := rt.Run(program); err != nil {
		t.Fatalf("run: %v", err)
	}

	report := out.String()
	for _, want := range []string{"phpscript", "Runtime => phpscript", "SAPI => cli", "Internal Functions => "} {
		if !strings.Contains(report, want) {
			t.Errorf("the report does not carry %q:\n%s", want, report)
		}
	}
}

func TestRegisterIgnoresArguments(t *testing.T) {
	t.Parallel()
	program, err := parser.Parse(`<?php $ok = phpinfo(32); echo $ok ? "[true]" : "[false]";`)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}

	var out strings.Builder
	rt := testutil.Runtime(t, &out, runner.Options{SAPI: "cli"})
	info.RegisterInfo(rt)
	if err := rt.Run(program); err != nil {
		t.Fatalf("run: %v", err)
	}
	if !strings.HasSuffix(out.String(), "[true]") {
		t.Errorf("phpinfo(32) did not return true:\n%s", out.String())
	}
}
