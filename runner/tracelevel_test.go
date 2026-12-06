package runner_test

import (
	"strings"
	"testing"

	rt "github.com/titpetric/phpscript/runner"
)

// TestTraceLevel covers every level, the zero value a configuration naming no
// level decodes to, and the refusal that keeps a misspelled level from reading
// as the default.
func TestTraceLevel(t *testing.T) {
	t.Parallel()

	t.Run("levels", func(t *testing.T) {
		tests := []struct {
			level rt.TraceLevel
			off   bool
			info  bool
			debug bool
		}{
			{level: "", info: true},
			{level: rt.TraceLevelInfo, info: true},
			{level: rt.TraceLevelDebug, debug: true},
			{level: rt.TraceLevelOff, off: true},
		}
		for _, test := range tests {
			t.Run(string(test.level), func(t *testing.T) {
				t.Parallel()
				if got := test.level.Off(); got != test.off {
					t.Errorf("Off() = %v, want %v", got, test.off)
				}
				if got := test.level.Info(); got != test.info {
					t.Errorf("Info() = %v, want %v", got, test.info)
				}
				if got := test.level.Debug(); got != test.debug {
					t.Errorf("Debug() = %v, want %v", got, test.debug)
				}
				if err := test.level.Check(); err != nil {
					t.Errorf("Check() = %v, want a level the runtime accepts", err)
				}
			})
		}

		if got := rt.TraceLevel("").Level(); got != rt.TraceLevelInfo {
			t.Errorf("the zero value reads as %q, want %q", got, rt.TraceLevelInfo)
		}
	})

	t.Run("check", func(t *testing.T) {
		err := rt.Options{TraceLevel: "verbose"}.Check()
		if err == nil {
			t.Fatal("Check() accepted a level the package does not define")
		}
		for _, want := range []string{"trace_level", `"verbose"`, "off", "info", "debug"} {
			if !strings.Contains(err.Error(), want) {
				t.Errorf("Check() = %q, want it to name %s", err, want)
			}
		}

		if err := (rt.Options{}).Check(); err != nil {
			t.Errorf("an unconfigured runner block = %v, want it accepted", err)
		}
	})
}
