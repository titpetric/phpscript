package engine_test

import (
	"strings"
	"testing"

	"github.com/titpetric/phpscript/flatstack/engine"
	"github.com/titpetric/phpscript/parser"
)

// compileSource parses and compiles source.
func compileSource(t *testing.T, source string) *engine.Program {
	t.Helper()
	ast, err := parser.Parse(source)
	if err != nil {
		t.Fatal(err)
	}
	program, err := engine.Compile(ast)
	if err != nil {
		t.Fatal(err)
	}
	return program
}

// fusedRunHost is the minimal host the semantics tests below need.
type fusedRunHost struct {
	engine.Host
	globals map[string]any
	out     strings.Builder
}

func (h *fusedRunHost) SetGlobal(name string, value any) bool {
	if _, ok := h.globals[name]; ok {
		h.globals[name] = value
		return true
	}
	return false
}

func (h *fusedRunHost) Lookup(name string) any { return h.globals[name] }

func (h *fusedRunHost) Echo(value any) error {
	switch v := value.(type) {
	case string:
		h.out.WriteString(v)
	case int64:
		h.out.WriteString(itoa(v))
	}
	return nil
}

func itoa(v int64) string {
	if v == 0 {
		return "0"
	}
	neg := v < 0
	if neg {
		v = -v
	}
	var b [20]byte
	i := len(b)
	for v > 0 {
		i--
		b[i] = byte('0' + v%10)
		v /= 10
	}
	if neg {
		i--
		b[i] = '-'
	}
	return string(b[i:])
}

// TestFusedStoreRetypes covers a folded store retyping the slot the way a
// plain store does: variable types are dynamic, as in PHP.
func TestFusedStoreRetypes(t *testing.T) {
	t.Parallel()
	program := compileSource(t, `<?php $s = "text"; $s = $a + $b; echo $s;`)
	host := &fusedRunHost{globals: map[string]any{"a": int64(1), "b": int64(2)}}
	if err := engine.Run(host, program); err != nil {
		t.Fatal(err)
	}
	if got := host.out.String(); got != "3" {
		t.Fatalf("output = %q, want 3", got)
	}
}
