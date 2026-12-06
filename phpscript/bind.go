// Package phpscript binds a PHP handler to a Go router.
package phpscript

import (
	"github.com/titpetric/phpscript/runner"
)

// Bind mounts handler on router at pattern, answering on a worker fork.
func Bind(router Router, rt *runner.Runtime, pattern string, handler any) error {
	callable, err := rt.AsCallable(handler)
	if err != nil {
		return err
	}
	router.Handle(pattern, rt.HandlerFunc(callable))
	return nil
}
