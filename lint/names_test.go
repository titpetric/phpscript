package lint_test

import (
	"testing"

	"github.com/titpetric/phpscript/lint"
)

func TestSetIncludeRegistersTheHostSurface(t *testing.T) {
	lint.SetInclude("")
	found := messages(t, "<?php\necho strlen(\"known\");\necho probe_undefined_name();\n")
	if !has(found, "call to undefined function probe_undefined_name()") {
		t.Errorf("findings = %v, want the undefined probe name reported", found)
	}
	if has(found, "call to undefined function strlen()") {
		t.Errorf("findings = %v, want the host binding accepted", found)
	}
}

func TestNamesAcceptsDeclaredAndGuardedFunctions(t *testing.T) {
	t.Parallel()
	found := messages(t, `<?php
function local_probe() { return 1; }
local_probe();
if (function_exists("probe_guarded")) {
	probe_guarded();
}
`)
	if has(found, "undefined function") {
		t.Errorf("findings = %v, want declared and guarded names accepted", found)
	}
}

func TestNamesReportsUndefinedNew(t *testing.T) {
	t.Parallel()
	found := messages(t, "<?php\n$row = new Probe_Missing();\n")
	if !has(found, `new: undefined class "Probe_Missing"`) {
		t.Errorf("findings = %v, want the undefined class reported", found)
	}
}

func TestNamesReportsUndefinedClassReferences(t *testing.T) {
	t.Parallel()
	found := messages(t, `<?php
Missing::run();
echo Missing::FLAG;
$value = Missing::$prop;
`)
	for _, want := range []string{
		"static call Missing::run(): unknown class",
		"class constant Missing::FLAG: unknown class",
		"static property Missing::$prop: unknown class",
	} {
		if !has(found, want) {
			t.Errorf("findings = %v, want %q", found, want)
		}
	}
}

func TestNamesAcceptsSelfAndClassName(t *testing.T) {
	t.Parallel()
	found := messages(t, `<?php
class Probe_Known {
	public static function make() {
		return new self();
	}
}
$row = new Probe_Known();
echo Probe_Known::class;
`)
	if has(found, "undefined class") || has(found, "unknown class") {
		t.Errorf("findings = %v, want declared and self references accepted", found)
	}
}
