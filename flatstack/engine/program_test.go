package engine_test

import (
	"testing"

	"github.com/titpetric/phpscript/flatstack/engine"
	"github.com/titpetric/phpscript/parser"
)

type semanticHost struct {
	engine.Host
	binary  []string
	entries []engine.Entry
	echoed  []any
}

func (h *semanticHost) SetGlobal(string, any) bool { return false }

func (h *semanticHost) Truthy(value any) bool {
	switch typed := value.(type) {
	case bool:
		return typed
	case string:
		return typed == "yes"
	}
	return false
}

func (h *semanticHost) Binary(op string, left, right any) (any, error) {
	h.binary = append(h.binary, op)
	return "host(" + op + ")", nil
}

func (h *semanticHost) Entries(any) []engine.Entry { return h.entries }

func (h *semanticHost) Echo(value any) error {
	h.echoed = append(h.echoed, value)
	return nil
}

func runHost(t *testing.T, host engine.Host, source string) {
	t.Helper()

	ast, err := parser.Parse(source)
	if err != nil {
		t.Fatal(err)
	}
	program, err := engine.Compile(ast)
	if err != nil {
		t.Fatal(err)
	}
	if err := engine.Run(host, program); err != nil {
		t.Fatal(err)
	}
}

func TestEntry(t *testing.T) {
	t.Parallel()
	host := &semanticHost{entries: []engine.Entry{
		{Key: "a", Value: int64(1)},
		{Key: "b", Value: int64(2)},
	}}

	runHost(t, host, `<?php $row = 0; foreach ($row as $key => $value) { echo $key; echo $value; }`)

	want := []any{"a", int64(1), "b", int64(2)}
	if len(host.echoed) != len(want) {
		t.Fatalf("echoed = %v, want %v", host.echoed, want)
	}
	for i, value := range want {
		if host.echoed[i] != value {
			t.Errorf("echoed[%d] = %v, want %v", i, host.echoed[i], value)
		}
	}

	host.echoed = nil
	runHost(t, host, `<?php $row = 0; foreach ($row as $value) { echo $value; }`)
	if len(host.echoed) != 2 || host.echoed[0] != int64(1) || host.echoed[1] != int64(2) {
		t.Errorf("echoed = %v, want the two values", host.echoed)
	}
}

func TestHost(t *testing.T) {
	t.Parallel()
	host := &semanticHost{}

	runHost(t, host, `<?php $n = 1.5; echo $n + 2;`)

	if len(host.binary) != 1 || host.binary[0] != "+" {
		t.Fatalf("the engine delegated %v to Binary, want one +", host.binary)
	}
	if len(host.echoed) != 1 || host.echoed[0] != "host(+)" {
		t.Fatalf("echoed = %v, want the value the host returned", host.echoed)
	}

	host.binary, host.echoed = nil, nil
	runHost(t, host, `<?php $n = 1; echo $n + 2;`)
	if len(host.binary) != 0 {
		t.Errorf("the engine delegated %v for two ints, want nothing", host.binary)
	}
	if len(host.echoed) != 1 || host.echoed[0] != int64(3) {
		t.Errorf("echoed = %v, want the VM's own 3", host.echoed)
	}

	host.echoed = nil
	runHost(t, host, `<?php $t = "yes"; $f = "no"; if ($t) { echo "taken"; } if ($f) { echo "untaken"; }`)
	if len(host.echoed) != 1 || host.echoed[0] != "taken" {
		t.Errorf("echoed = %v, want only the branch Truthy allowed", host.echoed)
	}
}

func TestCoalesceCompiles(t *testing.T) {
	t.Parallel()
	host := &semanticHost{}
	runHost(t, host, `<?php $a = 7; echo $a ?? 1; $b = null; echo $b ?? 2; echo 3 ?? 4;`)

	want := []any{int64(7), int64(2), int64(3)}
	if len(host.echoed) != len(want) {
		t.Fatalf("echoed = %v, want %v", host.echoed, want)
	}
	for i, value := range want {
		if host.echoed[i] != value {
			t.Errorf("echoed[%d] = %v, want %v", i, host.echoed[i], value)
		}
	}
	if len(host.binary) != 0 {
		t.Errorf("the host saw %v, want no operator", host.binary)
	}
}
