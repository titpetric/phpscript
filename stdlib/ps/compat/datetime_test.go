package compat_test

import (
	"io"
	"strconv"
	"testing"
	"time"

	"github.com/titpetric/phpscript/internal/testutil"
	"github.com/titpetric/phpscript/runner"
	"github.com/titpetric/phpscript/stdlib/ps/compat"
)

// epoch is a fixed instant, 2023-11-14 22:13:20 UTC. A test reading a local
// rendering back computes the expected value from time.Local, and the assertions
// hold in whatever timezone the host runs in.
const epoch = int64(1700000000)

// callBinding resolves a function Register installed and calls it.
func callBinding(t *testing.T, rt *runner.Runtime, name string, args ...any) any {
	t.Helper()
	fn, ok := rt.Callable(name)
	if !ok {
		t.Fatalf("%s is not registered", name)
	}
	got, err := fn(args...)
	if err != nil {
		t.Fatalf("%s: %v", name, err)
	}
	return got
}

// TestDateTime covers strtotime and date as compat.Register installs them.
func TestDateTime(t *testing.T) {
	t.Parallel()
	rt := testutil.Runtime(t, io.Discard, runner.Options{})
	compat.Register(rt)

	t.Run("strtotime spellings", func(t *testing.T) {
		for _, test := range []struct {
			value string
			base  []int64
			want  any
		}{
			{value: "@1700000000", want: epoch},
			{value: "@1700000000.75", want: epoch},
			{value: "  @1700000000  ", want: epoch},
			{value: "now", base: []int64{epoch}, want: epoch},
			{value: "NOW", base: []int64{epoch}, want: epoch},
			{value: "", want: false},
			{value: "   ", want: false},
			{value: "next thursday", want: false},
		} {
			args := []any{test.value}
			for _, base := range test.base {
				args = append(args, base)
			}
			if got := callBinding(t, rt, "strtotime", args...); got != test.want {
				t.Errorf("strtotime(%q) = %#v, want %#v", test.value, got, test.want)
			}
		}
	})

	t.Run("strtotime reads what date wrote", func(t *testing.T) {
		for _, format := range []string{"Y-m-d H:i:s", "Y-m-d", "Y-m-d\\TH:i:s"} {
			rendered := callBinding(t, rt, "date", format, epoch)
			got := callBinding(t, rt, "strtotime", rendered)

			want := any(epoch)
			if format == "Y-m-d" {
				year, month, day := time.Unix(epoch, 0).In(time.Local).Date()
				want = time.Date(year, month, day, 0, 0, 0, 0, time.Local).Unix()
			}
			if got != want {
				t.Errorf("strtotime(date(%q)) = %#v for %q, want %#v", format, got, rendered, want)
			}
		}
	})

	t.Run("format characters", func(t *testing.T) {
		local := time.Unix(epoch, 0).In(time.Local)
		hour12 := local.Hour() % 12
		if hour12 == 0 {
			hour12 = 12
		}

		for _, test := range []struct {
			format string
			want   string
		}{
			{format: "U", want: strconv.FormatInt(epoch, 10)},
			{format: "Y", want: strconv.Itoa(local.Year())},
			{format: "y", want: pad(local.Year() % 100)},
			{format: "m", want: pad(int(local.Month()))},
			{format: "n", want: strconv.Itoa(int(local.Month()))},
			{format: "d", want: pad(local.Day())},
			{format: "j", want: strconv.Itoa(local.Day())},
			{format: "H", want: pad(local.Hour())},
			{format: "G", want: strconv.Itoa(local.Hour())},
			{format: "h", want: pad(hour12)},
			{format: "g", want: strconv.Itoa(hour12)},
			{format: "i", want: pad(local.Minute())},
			{format: "s", want: pad(local.Second())},
			{format: `\Y`, want: "Y"},
			{format: `\\`, want: `\`},
			{format: "D", want: "D"},
			{format: "M", want: "M"},
			{format: "-/: ", want: "-/: "},
		} {
			if got := callBinding(t, rt, "date", test.format, epoch).(string); got != test.want {
				t.Errorf("date(%q) = %q, want %q", test.format, got, test.want)
			}
		}
	})

	t.Run("midnight is twelve", func(t *testing.T) {
		midnight := time.Date(2023, time.November, 14, 0, 0, 0, 0, time.Local).Unix()
		if got := callBinding(t, rt, "date", "g", midnight); got != "12" {
			t.Errorf(`date("g") at midnight = %q, want "12"`, got)
		}
		if got := callBinding(t, rt, "date", "h", midnight); got != "12" {
			t.Errorf(`date("h") at midnight = %q, want "12"`, got)
		}
		if got := callBinding(t, rt, "date", "H", midnight); got != "00" {
			t.Errorf(`date("H") at midnight = %q, want "00"`, got)
		}
	})
}

// pad renders a two-digit field the way the formatter's %02d does.
func pad(value int) string {
	if value < 10 {
		return "0" + strconv.Itoa(value)
	}
	return strconv.Itoa(value)
}
