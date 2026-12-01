package autoload

import (
	"testing"
)

func TestTokenDeclarations(t *testing.T) {
	src := "<?php\n\nnamespace Acme\\Sub;\n\nclass Thing {}\ninterface Hook {}\ntrait Helper {}\n"
	names := tokenDeclarations(src)
	want := []string{"Acme\\Sub\\Thing", "Acme\\Sub\\Hook", "Acme\\Sub\\Helper"}
	if len(names) != len(want) {
		t.Fatalf("names = %v, want %v", names, want)
	}
	for i := range want {
		if names[i] != want[i] {
			t.Fatalf("names = %v, want %v", names, want)
		}
	}
}
