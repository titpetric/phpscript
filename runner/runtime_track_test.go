package runner_test

import (
	"slices"
	"testing"

	rt "github.com/titpetric/phpscript/runner"
)

func TestTrack(t *testing.T) {
	t.Parallel()
	r := mustNew(t, nil, rt.Options{})
	r.RegisterFunc("kept", func() int { return 1 })
	r.RegisterFunc("swapped", func() int { return 1 })
	d := r.Track(func(r *rt.Runtime) {
		r.RegisterFunc("added", func() int { return 2 })
		r.RegisterFunc("swapped", func() int { return 2 })
		r.RegisterConstructor("Added\\Class", func() int { return 3 })
	})
	if !slices.Equal(d.Funcs, []string{"added"}) {
		t.Errorf("Funcs = %v", d.Funcs)
	}
	if !slices.Equal(d.Replaced, []string{"swapped"}) {
		t.Errorf("Replaced = %v", d.Replaced)
	}
	if !slices.Equal(d.Classes, []string{"Added\\Class"}) {
		t.Errorf("Classes = %v", d.Classes)
	}
}

func TestNamespacesListed(t *testing.T) {
	rt.RegisterNamespace(`\Test\Listed\Area`, func(*rt.Runtime) {})
	if !slices.Contains(rt.Namespaces(), `Test\Listed\Area`) {
		t.Errorf("not listed: %v", rt.Namespaces())
	}
}
