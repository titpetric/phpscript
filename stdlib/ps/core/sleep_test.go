package core_test

import (
	"io"
	"testing"
	"time"

	"github.com/titpetric/phpscript/internal/testutil"
	"github.com/titpetric/phpscript/runner"
	"github.com/titpetric/phpscript/stdlib"
)

// TestSleep covers the durations sleep() and usleep() accept and the negative
// count they refuse.
func TestSleep(t *testing.T) {
	t.Parallel()
	rt := testutil.Runtime(t, io.Discard, runner.Options{})
	stdlib.Register(rt)

	sleep, ok := rt.Callable("sleep")
	if !ok {
		t.Fatal("sleep is not registered")
	}
	usleep, ok := rt.Callable("usleep")
	if !ok {
		t.Fatal("usleep is not registered")
	}

	t.Run("zero duration returns without waiting", func(t *testing.T) {
		start := time.Now()
		if got, err := sleep(int64(0)); err != nil || got != int64(0) {
			t.Fatalf("sleep(0) = %v, %v, want 0, nil", got, err)
		}
		if _, err := usleep(int64(0)); err != nil {
			t.Fatalf("usleep(0) = %v, want nil", err)
		}
		if elapsed := time.Since(start); elapsed > time.Second {
			t.Errorf("the calls took %v, want a prompt return", elapsed)
		}
	})

	t.Run("a positive duration runs the clock down", func(t *testing.T) {
		const d = 20 * time.Millisecond
		start := time.Now()
		if _, err := usleep(int64(d / time.Microsecond)); err != nil {
			t.Fatalf("usleep: %v", err)
		}
		if elapsed := time.Since(start); elapsed < d {
			t.Errorf("usleep returned after %v, want at least %v", elapsed, d)
		}
	})

	t.Run("negative durations are refused", func(t *testing.T) {
		if _, err := sleep(int64(-1)); err == nil {
			t.Error("sleep(-1) returned no error")
		}
		if _, err := usleep(int64(-1)); err == nil {
			t.Error("usleep(-1) returned no error")
		}
	})
}
