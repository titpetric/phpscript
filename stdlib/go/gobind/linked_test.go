package gobind_test

import (
	"testing"

	"github.com/titpetric/phpscript/stdlib/go/gobind"
)

// TestLinked covers the gate on the packages a binding may bind: a package
// this build links answers; a package it does not refuses, whatever go holds.
func TestLinked(t *testing.T) {
	t.Parallel()
	for _, path := range []string{"net/http", "encoding/json", "database/sql", "strings", "slices", "fmt"} {
		if !gobind.Linked(path) {
			t.Errorf("%s is bound and does not read as linked", path)
		}
	}
	for _, path := range []string{
		"net/rpc", "go/ast", "testing", "runtime/trace",
		"internal/abi", "crypto/internal/fips140", "github.com/titpetric/gozero",
	} {
		if gobind.Linked(path) {
			t.Errorf("%s reads as linked", path)
		}
	}
}
