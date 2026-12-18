package runner_test

import (
	"io"
	"testing"

	"github.com/titpetric/phpscript/internal/testutil"
	"github.com/titpetric/phpscript/runner"
	"github.com/titpetric/phpscript/stdlib"
)

func benchCalls(b *testing.B, body string) {
	rt := testutil.Runtime(b, io.Discard, runner.Options{})
	stdlib.Register(rt)
	rt.FreezeStdlib()
	program, err := rt.Load(`<?php for ($i = 0; $i < 100; $i++) { ` + body + ` }`)
	if err != nil {
		b.Fatal(err)
	}
	b.ReportAllocs()
	for b.Loop() {
		if err := rt.Run(program); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkDispatchFast(b *testing.B) {
	benchCalls(b, `strtoupper("abc");`)
}

func BenchmarkDispatchReflect(b *testing.B) {
	benchCalls(b, `dirname("/a/b/c");`)
}

func BenchmarkDispatchStrPos(b *testing.B) {
	benchCalls(b, `strpos("hello world", "world");`)
}

func BenchmarkDispatchBaseline(b *testing.B) {
	benchCalls(b, ``)
}

func BenchmarkDispatchSprintf(b *testing.B) {
	benchCalls(b, `sprintf("%s-%d", "a", 3);`)
}
