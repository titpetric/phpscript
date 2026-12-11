package ps_test

import (
	"strings"
	"testing"
)

func TestClosureFromCallable(t *testing.T) {
	t.Parallel()
	got := runPHP(t, `<?php
		function double($x) { return $x * 2; }
		$c = Closure::fromCallable("double");
		echo $c(21);
	`)
	if got != "42" {
		t.Errorf("the closure answered %q, want %q", got, "42")
	}

	got = runPHP(t, `<?php
		$literal = function ($x) { return $x + 1; };
		$c = Closure::fromCallable($literal);
		echo $c(41);
	`)
	if got != "42" {
		t.Errorf("a closure literal round-tripped to %q, want %q", got, "42")
	}

	got = runPHP(t, `<?php
		try { Closure::fromCallable("no_such_function"); }
		catch (Exception $e) { echo $e->getMessage(); }
	`)
	if !strings.Contains(got, "not callable") {
		t.Errorf("an uncallable name reported %q, want a message naming it as not callable", got)
	}
}

func TestClosureBind(t *testing.T) {
	t.Parallel()
	got := runPHP(t, `<?php
		$fn = function () { return 7; };
		$bound = Closure::bind($fn, null);
		echo $bound();
	`)
	if got != "7" {
		t.Errorf("the bound closure answered %q, want %q", got, "7")
	}

	got = runPHP(t, `<?php
		$fn = function () { return 7; };
		try { Closure::bind($fn, 1); }
		catch (Exception $e) { echo $e->getMessage(); }
	`)
	if !strings.Contains(got, "rebinding $this is not supported") {
		t.Errorf("a non-null scope reported %q, want the refusal", got)
	}
}
