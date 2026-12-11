package ps_test

import (
	"bytes"
	"testing"

	"github.com/titpetric/phpscript/runner"
	"github.com/titpetric/phpscript/stdlib/ps"
)

func TestRegisterWrapper(t *testing.T) {
	t.Parallel()

	t.Run("a write then a read share the handle", func(t *testing.T) {
		store := &bytes.Buffer{}
		var open ps.Wrapper = func(*runner.Runtime, string, string) (any, error) {
			return store, nil
		}
		ps.RegisterWrapper("wrapperprobe", open)

		got := runPHP(t, `<?php
echo file_put_contents("php://wrapperprobe", "written");
echo "/";
echo file_get_contents("php://wrapperprobe");`)
		if want := "7/written"; got != want {
			t.Errorf("echoed %q, want %q", got, want)
		}
	})

	t.Run("the scheme folds case", func(t *testing.T) {
		store := &bytes.Buffer{}
		ps.RegisterWrapper("WrapperCase", func(*runner.Runtime, string, string) (any, error) {
			return store, nil
		})

		if got := runPHP(t, `<?php echo file_put_contents("php://wrappercase", "x");`); got != "1" {
			t.Errorf("echoed %q, want 1", got)
		}
	})

	t.Run("a slash falls back to the head", func(t *testing.T) {
		store := &bytes.Buffer{}
		ps.RegisterWrapper("wrapperslash", func(*runner.Runtime, string, string) (any, error) {
			return store, nil
		})

		if got := runPHP(t, `<?php echo file_put_contents("php://wrapperslash/extra", "x");`); got != "1" {
			t.Errorf("echoed %q, want 1", got)
		}
	})

	t.Run("a nil handle refuses the scheme", func(t *testing.T) {
		ps.RegisterWrapper("wrapperrefuse", func(*runner.Runtime, string, string) (any, error) {
			return nil, nil
		})

		got := runPHP(t, `<?php
var_export(file_put_contents("php://wrapperrefuse", "x"));
echo "/";
var_export(fopen("php://wrapperrefuse", "r"));`)
		if want := "false/false"; got != want {
			t.Errorf("echoed %q, want %q", got, want)
		}
	})
}
