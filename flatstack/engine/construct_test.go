package engine_test

import (
	"strings"
	"testing"

	"github.com/titpetric/phpscript/flatstack/engine"
	"github.com/titpetric/phpscript/parser"
)

func TestCompileConstructor(t *testing.T) {
	t.Parallel()
	ast, err := parser.Parse(`<?php class Box { public $value; public function __construct($value) { $this->value = $value; } } $b = new Box(3);`)
	if err != nil {
		t.Fatal(err)
	}
	program, err := engine.Compile(ast)
	if err != nil {
		t.Fatalf("Compile rejected a class constructor: %v", err)
	}
	if program == nil {
		t.Fatal("Compile returned no program")
	}
}

func TestCompileTryFinallyWithoutCatch(t *testing.T) {
	t.Parallel()
	ast, err := parser.Parse(`<?php try { echo "body"; } finally { echo "finally"; }`)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := engine.Compile(ast); err != nil {
		if strings.Contains(err.Error(), "try without catch") {
			t.Fatalf("Compile still refuses try without catch: %v", err)
		}
		t.Fatalf("Compile rejected try/finally: %v", err)
	}
}
