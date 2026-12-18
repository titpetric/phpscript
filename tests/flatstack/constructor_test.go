package flatstack_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/titpetric/phpscript/flatstack"
	"github.com/titpetric/phpscript/internal/testutil"
	"github.com/titpetric/phpscript/parser"
	"github.com/titpetric/phpscript/stdlib"
)

func TestFlatstackCompilesConstructors(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name    string
		source  string
		want    string
		wantErr string
	}{
		{
			name: "defaults and constructor body",
			source: `<?php
class Counter {
	public $start = 10;
	public $step = 2;
	public $total;
	public function __construct($step = 2) {
		$this->step = $step;
		$this->total = $this->start;
	}
	public function bump($times = 1) {
		for ($i = 0; $i < $times; $i++) { $this->total += $this->step; }
		return $this->total;
	}
}
$default = new Counter();
echo $default->bump(), ",", (new Counter(5))->bump(2), ",", (new Counter(3))->bump();
`,
			want: "12,20,13",
		},
		{
			name:   "dynamic class name",
			source: `<?php class Png { public $tag; public function __construct($tag = "") { $this->tag = $tag; } } $name = "Png"; $one = new $name("native"); echo $one->tag;`,
			want:   "native",
		},
		{
			name:   "constructor can throw and the caller catches",
			source: `<?php class Guard { public function __construct($ok) { if (!$ok) { throw new RuntimeException("bad"); } } } try { new Guard(false); echo "no"; } catch (RuntimeException $e) { echo $e->getMessage(); }`,
			want:   "bad",
		},
		{
			name:   "constructor without variables",
			source: `<?php class EmptyBox { public function __construct() {} } echo get_class(new EmptyBox), ":", (new EmptyBox) instanceof EmptyBox ? "yes" : "no";`,
			want:   "EmptyBox:yes",
		},
		{
			name:   "PHP4 style constructor runs",
			source: `<?php class Legacy { public $value; public function Legacy($value) { $this->value = $value; } } echo (new Legacy("ok"))->value;`,
			want:   "ok",
		},
		{
			name:   "constructor return value is discarded",
			source: `<?php class Ret { public $value = "kept"; public function __construct() { return "ignored"; } } $r = new Ret(); echo $r->value;`,
			want:   "kept",
		},
		{
			name:    "uncaught constructor error propagates",
			source:  `<?php class Boom { public function __construct() { throw new RuntimeException("boom"); } } new Boom();`,
			wantErr: "boom",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			program, err := parser.Parse(test.source)
			if err != nil {
				t.Fatal(err)
			}
			if err := flatstack.Supports(program); err != nil {
				t.Fatalf("expected native bytecode support: %v", err)
			}
			var output strings.Builder
			runtime := testutil.FlatRuntime(t, &output, flatstack.Options{})
			stdlib.Register(runtime)
			err = runtime.Run(program)
			switch {
			case test.wantErr == "" && err != nil:
				t.Fatalf("run: %v", err)
			case test.wantErr != "" && err == nil:
				t.Fatalf("run returned no error, want one containing %q", test.wantErr)
			case test.wantErr != "" && !strings.Contains(err.Error(), test.wantErr):
				t.Fatalf("error = %v, want one containing %q", err, test.wantErr)
			}
			if got := output.String(); got != test.want {
				t.Fatalf("output = %q, want %q", got, test.want)
			}
		})
	}
}

func TestFlatstackGoConstructorStillWins(t *testing.T) {
	t.Parallel()
	program, err := parser.Parse(`<?php class Storage {} $s = new Storage; echo get_class($s);`)
	if err != nil {
		t.Fatal(err)
	}
	if err := flatstack.Supports(program); err != nil {
		t.Fatalf("expected native bytecode support: %v", err)
	}
	var output strings.Builder
	runtime := testutil.FlatRuntime(t, &output, flatstack.Options{})
	runtime.RegisterConstructor("Storage", func() (any, error) { return errors.New("host"), nil })
	stdlib.Register(runtime)
	if err := runtime.Run(program); err != nil {
		t.Fatal(err)
	}
	if got := output.String(); got == "Storage" {
		t.Fatal("the PHP declaration shadowed a registered Go constructor")
	}
}
