package ps_test

import (
	"testing"

	"github.com/titpetric/phpscript/stdlib/ps"
)

func TestAreas(t *testing.T) {
	t.Parallel()
	if len(ps.Areas) == 0 {
		t.Fatal("Areas holds no area")
	}
	for _, area := range ps.Areas {
		if area.Name == "" || area.Installer == nil {
			t.Errorf("area %+v names no installer", area)
		}
	}
}
