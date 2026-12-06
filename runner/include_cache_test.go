package runner_test

import (
	"fmt"
	"testing"

	"github.com/titpetric/phpscript/model"
	rt "github.com/titpetric/phpscript/runner"
)

// TestIncludeCache covers storing a parsed program at the cleaned path, the
// capacity bound that keeps a long-running process from growing one entry per
// path, and the heap a precompile pass reports adding.
func TestIncludeCache(t *testing.T) {
	t.Parallel()

	t.Run("store", func(t *testing.T) {
		cache := rt.NewIncludeCache()
		if got := cache.Len(); got != 0 {
			t.Errorf("Len() = %d on a fresh cache, want 0", got)
		}
		if _, ok := cache.Get("/app/lib.php"); ok {
			t.Error("Get() = true on a fresh cache")
		}

		prog := &model.Program{}
		cache.Set("/app/lib.php", prog)
		got, ok := cache.Get("/app/lib.php")
		if !ok {
			t.Fatal("Get() = false after Set")
		}
		if got != prog {
			t.Error("Get() answered another program")
		}
		if n := cache.Len(); n != 1 {
			t.Errorf("Len() = %d after one Set, want 1", n)
		}

		cache.Clear()
		if n := cache.Len(); n != 0 {
			t.Errorf("Len() = %d after Clear, want 0", n)
		}
	})

	t.Run("capacity", func(t *testing.T) {
		cache := rt.NewIncludeCacheWithCapacity(2)
		cache.Set("/a.php", &model.Program{})
		cache.Set("/b.php", &model.Program{})
		cache.Set("/c.php", &model.Program{})
		if got := cache.Len(); got != 2 {
			t.Errorf("Len() = %d at a capacity of two, want 2", got)
		}

		// A capacity of zero or less reads as the default: the cache takes at
		// most DefaultMaxCacheSize entries and evicts past it.
		for _, capacity := range []int{0, -1} {
			bounded := rt.NewIncludeCacheWithCapacity(capacity)
			for i := 0; i < rt.DefaultMaxCacheSize+1; i++ {
				bounded.Set(fmt.Sprintf("/%d.php", i), &model.Program{})
			}
			if got := bounded.Len(); got != rt.DefaultMaxCacheSize {
				t.Errorf("a capacity of %d holds %d entries, want %d", capacity, got, rt.DefaultMaxCacheSize)
			}
		}
	})

	t.Run("account", func(t *testing.T) {
		cache := rt.NewIncludeCache()
		if got := cache.Precompiled(); got != 0 {
			t.Errorf("Precompiled() = %d before a pass, want 0", got)
		}

		cache.Account(2048)
		cache.Account(1024)
		if got, want := cache.Precompiled(), int64(3072); got != want {
			t.Errorf("Precompiled() = %d after two passes, want %d", got, want)
		}

		cache.Account(-512)
		if got, want := cache.Precompiled(), int64(3072); got != want {
			t.Errorf("Precompiled() = %d after a negative figure, want %d", got, want)
		}

		var absent *rt.IncludeCache
		absent.Account(1024)
		if got := absent.Precompiled(); got != 0 {
			t.Errorf("a nil cache reports %d, want 0", got)
		}
	})
}
