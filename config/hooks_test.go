package config_test

import (
	"testing"

	"github.com/titpetric/phpscript/config"
)

func TestHooks(t *testing.T) {
	t.Parallel()
	hooks := config.Hooks{Setup: "setup.php", Teardown: "teardown.php"}
	if hooks.Setup != "setup.php" || hooks.Teardown != "teardown.php" {
		t.Errorf("Hooks lost a field: %+v", hooks)
	}

	if empty := (config.Hooks{}); empty.Setup != "" || empty.Teardown != "" {
		t.Errorf("the zero Hooks names a file: %+v", empty)
	}

	if only := (config.Hooks{Teardown: "drop.php"}); only.Setup != "" {
		t.Errorf("declaring Teardown filled Setup: %+v", only)
	}
}
