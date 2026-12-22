package bindings

import (
	"bytes"

	"github.com/titpetric/phpscript/runner"
	"github.com/titpetric/phpscript/stdlib/go/gobind"
)

func init() {
	runner.RegisterNamespace(gobind.Namespace("bytes"), func(rt *runner.Runtime) {
		gobind.For("bytes").
			// Runtime\Go\Bytes\Clone returns a copy of $b.
			Bind("Clone", bytes.Clone).
			// Runtime\Go\Bytes\Compare compares $a and $b lexically.
			Bind("Compare", bytes.Compare).
			// Runtime\Go\Bytes\Contains reports whether $subslice is within $b.
			Bind("Contains", bytes.Contains).
			// Runtime\Go\Bytes\ContainsAny reports whether any character of $chars is within $b.
			Bind("ContainsAny", bytes.ContainsAny).
			// Runtime\Go\Bytes\ContainsRune reports whether $r is within $b.
			Bind("ContainsRune", bytes.ContainsRune).
			// Runtime\Go\Bytes\Count counts the non-overlapping instances of $sep in $s.
			Bind("Count", bytes.Count).
			// Runtime\Go\Bytes\Equal reports whether $a and $b are byte-for-byte equal.
			Bind("Equal", bytes.Equal).
			// Runtime\Go\Bytes\EqualFold reports whether $s and $t are equal under Unicode case-folding.
			Bind("EqualFold", bytes.EqualFold).
			// Runtime\Go\Bytes\Fields splits $s around runs of white space.
			Bind("Fields", bytes.Fields).
			// Runtime\Go\Bytes\HasPrefix reports whether $s begins with $prefix.
			Bind("HasPrefix", bytes.HasPrefix).
			// Runtime\Go\Bytes\HasSuffix reports whether $s ends with $suffix.
			Bind("HasSuffix", bytes.HasSuffix).
			// Runtime\Go\Bytes\Index returns the byte index of the first $sep in $s, or -1.
			Bind("Index", bytes.Index).
			// Runtime\Go\Bytes\IndexAny returns the byte index of the first character of $chars in $s, or -1.
			Bind("IndexAny", bytes.IndexAny).
			// Runtime\Go\Bytes\IndexByte returns the byte index of the first $c in $b, or -1.
			Bind("IndexByte", bytes.IndexByte).
			// Runtime\Go\Bytes\IndexRune returns the byte index of the first $r in $s, or -1.
			Bind("IndexRune", bytes.IndexRune).
			// Runtime\Go\Bytes\Join concatenates the slices of $s with $sep.
			Bind("Join", bytes.Join).
			// Runtime\Go\Bytes\LastIndex returns the byte index of the last $sep in $s, or -1.
			Bind("LastIndex", bytes.LastIndex).
			// Runtime\Go\Bytes\LastIndexAny returns the byte index of the last character of $chars in $s, or -1.
			Bind("LastIndexAny", bytes.LastIndexAny).
			// Runtime\Go\Bytes\LastIndexByte returns the byte index of the last $c in $b, or -1.
			Bind("LastIndexByte", bytes.LastIndexByte).
			// Runtime\Go\Bytes\Repeat returns $b repeated $count times.
			Bind("Repeat", bytes.Repeat).
			// Runtime\Go\Bytes\Replace replaces the first $n instances of $old in $s with $new.
			Bind("Replace", bytes.Replace).
			// Runtime\Go\Bytes\ReplaceAll replaces every $old in $s with $new.
			Bind("ReplaceAll", bytes.ReplaceAll).
			// Runtime\Go\Bytes\Runes returns the runes of $s.
			Bind("Runes", bytes.Runes).
			// Runtime\Go\Bytes\Split slices $s into substrings separated by $sep.
			Bind("Split", bytes.Split).
			// Runtime\Go\Bytes\SplitAfter slices $s after each $sep.
			Bind("SplitAfter", bytes.SplitAfter).
			// Runtime\Go\Bytes\SplitAfterN slices $s into at most $n pieces after each $sep.
			Bind("SplitAfterN", bytes.SplitAfterN).
			// Runtime\Go\Bytes\SplitN slices $s into at most $n substrings separated by $sep.
			Bind("SplitN", bytes.SplitN).
			// Runtime\Go\Bytes\Title returns $s with its words title-cased.
			Bind("Title", bytes.Title).
			// Runtime\Go\Bytes\ToLower returns $s with its letters in lower case.
			Bind("ToLower", bytes.ToLower).
			// Runtime\Go\Bytes\ToTitle returns $s with its letters in title case.
			Bind("ToTitle", bytes.ToTitle).
			// Runtime\Go\Bytes\ToUpper returns $s with its letters in upper case.
			Bind("ToUpper", bytes.ToUpper).
			// Runtime\Go\Bytes\ToValidUTF8 replaces invalid UTF-8 runs in $s with $replacement.
			Bind("ToValidUTF8", bytes.ToValidUTF8).
			// Runtime\Go\Bytes\Trim returns $s without the leading and trailing characters of $cutset.
			Bind("Trim", bytes.Trim).
			// Runtime\Go\Bytes\TrimLeft returns $s without the leading characters of $cutset.
			Bind("TrimLeft", bytes.TrimLeft).
			// Runtime\Go\Bytes\TrimPrefix returns $s without the leading $prefix.
			Bind("TrimPrefix", bytes.TrimPrefix).
			// Runtime\Go\Bytes\TrimRight returns $s without the trailing characters of $cutset.
			Bind("TrimRight", bytes.TrimRight).
			// Runtime\Go\Bytes\TrimSpace returns $s without leading and trailing white space.
			Bind("TrimSpace", bytes.TrimSpace).
			// Runtime\Go\Bytes\TrimSuffix returns $s without the trailing $suffix.
			Bind("TrimSuffix", bytes.TrimSuffix).
			// Runtime\Go\Bytes\NewReader returns a reader that reads from $b.
			Bind("NewReader", bytes.NewReader).
			// Runtime\Go\Bytes\NewBuffer returns a buffer holding $buf.
			Bind("NewBuffer", bytes.NewBuffer).
			// Runtime\Go\Bytes\NewBufferString returns a buffer holding $s.
			Bind("NewBufferString", bytes.NewBufferString).
			// Runtime\Go\Bytes\MinRead is the minimum size returned by Buffer.Read.
			Bind("MinRead", bytes.MinRead).
			// Runtime\Go\Bytes\ErrTooLarge reports a buffer that cannot grow.
			Bind("ErrTooLarge", bytes.ErrTooLarge).
			Register(rt)
	})
}
