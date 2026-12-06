package bindings

import (
	"strconv"

	"github.com/titpetric/phpscript/runner"
	"github.com/titpetric/phpscript/stdlib/go/gobind"
)

func init() {
	runner.RegisterNamespace(gobind.Namespace("strconv"), func(rt *runner.Runtime) {
		gobind.For("strconv").
			// Runtime\Go\Strconv\Atoi parses $s as a base-10 integer.
			Bind("Atoi", strconv.Atoi).
			// Runtime\Go\Strconv\Itoa renders $i in base 10.
			Bind("Itoa", strconv.Itoa).
			// Runtime\Go\Strconv\ParseInt parses $s in $base with $bitSize.
			Bind("ParseInt", strconv.ParseInt).
			// Runtime\Go\Strconv\FormatInt renders $i in $base.
			Bind("FormatInt", strconv.FormatInt).
			// Runtime\Go\Strconv\ParseFloat parses $s as a float with $bitSize.
			Bind("ParseFloat", strconv.ParseFloat).
			// Runtime\Go\Strconv\FormatFloat renders $f with $fmt and $prec.
			Bind("FormatFloat", strconv.FormatFloat).
			// Runtime\Go\Strconv\ParseBool parses $s as a boolean.
			Bind("ParseBool", strconv.ParseBool).
			// Runtime\Go\Strconv\FormatBool renders $b as "true" or "false".
			Bind("FormatBool", strconv.FormatBool).
			Register(rt)
	})
}
