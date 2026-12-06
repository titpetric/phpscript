package runner_test

import (
	"testing"

	rt "github.com/titpetric/phpscript/runner"
)

// TestScriptEnvironment covers the values getenv() reads. A nil environment is
// the process environment, as a CLI run sees. A host that configured one
// passes it instead. A site sees the variables it declared, and the operator's
// process variables stay out. ScriptEnvironment holds the infrastructure names
// back either way.
func TestScriptEnvironment(t *testing.T) {
	configured := rt.ScriptEnvironment([]string{
		"APP_ENV=production",
		"EMPTY=",
		rt.InfrastructurePrefix + "SECRET=held back",
		"=no name",
		"HAS=an=equals",
	})

	if got := configured["APP_ENV"]; got != "production" {
		t.Errorf("APP_ENV = %q, want production", got)
	}
	if value, present := configured["EMPTY"]; !present || value != "" {
		t.Errorf("EMPTY = %q, %v, want an empty value that is present", value, present)
	}
	if got := configured["HAS"]; got != "an=equals" {
		t.Errorf("HAS = %q, want everything past the first equals", got)
	}
	if _, present := configured[rt.InfrastructurePrefix+"SECRET"]; present {
		t.Error("an infrastructure variable reached the script environment")
	}
	if _, present := configured[""]; present {
		t.Error("an entry with no name reached the script environment")
	}

	// A configured environment holds exactly the variables a script sees. A
	// variable the process holds and the host did not declare is absent.
	t.Setenv("PHPSCRIPT_TEST_ONLY_IN_PROCESS", "1")
	if _, present := configured["PHPSCRIPT_TEST_ONLY_IN_PROCESS"]; present {
		t.Error("a process variable reached a configured environment")
	}
	if _, present := rt.ScriptEnvironment(nil)["PHPSCRIPT_TEST_ONLY_IN_PROCESS"]; !present {
		t.Error("a nil environment did not read the process one")
	}
}
