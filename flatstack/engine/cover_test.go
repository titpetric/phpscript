package engine_test

import (
	"testing"

	"github.com/titpetric/phpscript/flatstack/engine"
	"github.com/titpetric/phpscript/parser"
)

// TestCompileCovered covers a compiled program counting each statement its hooks run.
func TestCompileCovered(t *testing.T) {
	t.Parallel()
	ast, err := parser.Parse(`<?php
$a = 1;
if ($a) {
	echo "yes";
} else {
	echo "no";
}`)
	if err != nil {
		t.Fatal(err)
	}
	program, err := engine.CompileCovered(ast, false)
	if err != nil {
		t.Fatal(err)
	}
	if len(program.CoverSites()) == 0 {
		t.Fatal("compiled no cover sites")
	}
	if len(program.CoverSites()) != len(program.CoverCounts()) {
		t.Fatalf("%d sites, %d counters", len(program.CoverSites()), len(program.CoverCounts()))
	}
	if err := engine.Run(&semanticHost{}, program); err != nil {
		t.Fatal(err)
	}
	var ran int
	for _, count := range program.CoverCounts() {
		if count > 0 {
			ran++
		}
	}
	if ran == 0 {
		t.Fatal("no counter recorded an execution")
	}
}

// TestCompileCoveredAtomic covers the one-time mark atomic mode records.
func TestCompileCoveredAtomic(t *testing.T) {
	t.Parallel()
	ast, err := parser.Parse(`<?php
for ($i = 0; $i < 3; $i++) {
	echo $i;
}`)
	if err != nil {
		t.Fatal(err)
	}
	program, err := engine.CompileCovered(ast, true)
	if err != nil {
		t.Fatal(err)
	}
	if err := engine.Run(&semanticHost{}, program); err != nil {
		t.Fatal(err)
	}
	for i, count := range program.CoverCounts() {
		if count > 1 {
			t.Errorf("counter %d = %d, want a mark", i, count)
		}
	}
}
