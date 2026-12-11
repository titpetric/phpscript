package ps_test

import (
	"strings"
	"testing"

	"github.com/titpetric/phpscript/internal/testutil"
	"github.com/titpetric/phpscript/parser"
	"github.com/titpetric/phpscript/runner"
	pkg "github.com/titpetric/phpscript/stdlib/ps"
)

func TestRegisterShutdown(t *testing.T) {
	t.Parallel()
	for _, test := range []struct {
		name string
		src  string
		want string
	}{
		{
			name: "runs after the script output",
			src:  `<?php register_shutdown_function(function() { echo "bye"; }); echo "hi";`,
			want: "hibye",
		},
		{
			name: "runs in registration order",
			src:  `<?php register_shutdown_function(function() { echo "a"; }); register_shutdown_function(function() { echo "b"; });`,
			want: "ab",
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			var out strings.Builder
			rt := testutil.Runtime(t, &out, runner.Options{})
			pkg.RegisterShutdown(rt)

			program, err := parser.Parse(test.src)
			if err != nil {
				t.Fatalf("parse: %v", err)
			}
			if err := rt.Run(program); err != nil {
				t.Fatalf("run: %v", err)
			}
			if out.String() != test.want {
				t.Errorf("printed %q, want %q", out.String(), test.want)
			}
		})
	}

	var out strings.Builder
	rt := testutil.Runtime(t, &out, runner.Options{})
	pkg.RegisterShutdown(rt)
	program, err := parser.Parse(`<?php register_shutdown_function(1);`)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if err := rt.Run(program); err == nil || !strings.Contains(err.Error(), "callable") {
		t.Errorf("run error = %v, want one naming a callable", err)
	}
}
