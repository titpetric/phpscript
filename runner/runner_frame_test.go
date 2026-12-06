package runner_test

import (
	"testing"
)

// TestFunctionCall covers the frame a callee starts from: positional arguments
// arrive by name, a skipped parameter takes its default, and a variadic tail
// collects into a single array.
func TestFunctionCall(t *testing.T) {
	t.Parallel()

	t.Run("defaults", func(t *testing.T) {
		out, err := runGlobals(t, nil, `<?php
function f($name, $count = 3, $plain) {
	echo $name, "|", $count, "|", $plain === null ? "null" : "set";
}
f("ada");
`)
		if err != nil {
			t.Fatalf("run: %v", err)
		}
		if want := "ada|3|null"; out != want {
			t.Errorf("output = %q, want %q", out, want)
		}
	})

	t.Run("variadic", func(t *testing.T) {
		out, err := runGlobals(t, nil, `<?php
function g($name, ...$rest) {
	$n = 0;
	foreach ($rest as $value) { $n++; }
	echo $name, "|", $n;
}
g("ada");
echo "\n";
g("ada", "a", "b");
`)
		if err != nil {
			t.Fatalf("run: %v", err)
		}
		if want := "ada|0\nada|2"; out != want {
			t.Errorf("output = %q, want %q", out, want)
		}
	})

	t.Run("short", func(t *testing.T) {
		out, err := runGlobals(t, nil, `<?php
function h($name, $second, ...$rest) {
	$n = 0;
	foreach ($rest as $value) { $n++; }
	echo $name, "|", $second === null ? "null" : "set", "|", $n;
}
h("ada");
`)
		if err != nil {
			t.Fatalf("run: %v", err)
		}
		if want := "ada|null|0"; out != want {
			t.Errorf("output = %q, want %q", out, want)
		}
	})
}
