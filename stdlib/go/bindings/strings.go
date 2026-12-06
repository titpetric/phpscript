package bindings

import (
	"strings"

	"github.com/titpetric/phpscript/runner"
	"github.com/titpetric/phpscript/stdlib/go/gobind"
)

func init() {
	runner.RegisterNamespace(gobind.Namespace("strings"), func(rt *runner.Runtime) {
		gobind.For("strings").
			// Runtime\Go\Strings\Fields splits $s around runs of white space.
			Bind("Fields", strings.Fields).
			// Runtime\Go\Strings\Split slices $s into all substrings separated by $sep.
			Bind("Split", strings.Split).
			// Runtime\Go\Strings\SplitN slices $s into at most $n substrings separated by $sep.
			Bind("SplitN", strings.SplitN).
			// Runtime\Go\Strings\Join joins $elems with $sep.
			Bind("Join", strings.Join).
			// Runtime\Go\Strings\NewReader returns a reader that reads from $s.
			Bind("NewReader", strings.NewReader).
			// Runtime\Go\Strings\Contains reports whether $substr is within $s.
			Bind("Contains", strings.Contains).
			// Runtime\Go\Strings\ContainsAny reports whether any character of $chars is within $s.
			Bind("ContainsAny", strings.ContainsAny).
			// Runtime\Go\Strings\HasPrefix reports whether $s begins with $prefix.
			Bind("HasPrefix", strings.HasPrefix).
			// Runtime\Go\Strings\HasSuffix reports whether $s ends with $suffix.
			Bind("HasSuffix", strings.HasSuffix).
			// Runtime\Go\Strings\Index returns the byte index of the first $substr in $s, or -1.
			Bind("Index", strings.Index).
			// Runtime\Go\Strings\LastIndex returns the byte index of the last $substr in $s, or -1.
			Bind("LastIndex", strings.LastIndex).
			// Runtime\Go\Strings\Count counts the non-overlapping instances of $substr in $s.
			Bind("Count", strings.Count).
			// Runtime\Go\Strings\Repeat returns $s repeated $count times.
			Bind("Repeat", strings.Repeat).
			// Runtime\Go\Strings\Replace replaces the first $n instances of $old in $s with $new.
			Bind("Replace", strings.Replace).
			// Runtime\Go\Strings\ReplaceAll replaces every $old in $s with $new.
			Bind("ReplaceAll", strings.ReplaceAll).
			// Runtime\Go\Strings\ToUpper returns $s with its letters in upper case.
			Bind("ToUpper", strings.ToUpper).
			// Runtime\Go\Strings\ToLower returns $s with its letters in lower case.
			Bind("ToLower", strings.ToLower).
			// Runtime\Go\Strings\TrimSpace returns $s without leading and trailing white space.
			Bind("TrimSpace", strings.TrimSpace).
			// Runtime\Go\Strings\Trim returns $s without the leading and trailing characters of $cutset.
			Bind("Trim", strings.Trim).
			// Runtime\Go\Strings\TrimPrefix returns $s without the leading $prefix.
			Bind("TrimPrefix", strings.TrimPrefix).
			// Runtime\Go\Strings\TrimSuffix returns $s without the trailing $suffix.
			Bind("TrimSuffix", strings.TrimSuffix).
			// Runtime\Go\Strings\EqualFold reports whether $s and $t are equal under Unicode case-folding.
			Bind("EqualFold", strings.EqualFold).
			Register(rt)
	})
}
