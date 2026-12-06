package runner_test

import (
	"strings"
	"testing"

	rt "github.com/titpetric/phpscript/runner"
)

// callArea runs src and answers its output, or the error a refused name raised.
func callArea(t *testing.T, src string) (string, error) {
	t.Helper()
	var out strings.Builder
	r := mustNew(t, &out, rt.Options{})
	r.RegisterFunc("probe_len", func() string { return "called" })
	program, err := r.Load(src)
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	err = r.Run(program)
	return out.String(), err
}

// TestAreaFunc covers the resolution of a name written with its area: the area
// must define the function, the match ignores case; a name outside `Runtime\PS`,
// `Runtime\PX` never reaches the source.
func TestAreaFunc(t *testing.T) {
	rt.SetAreaMembers(func() map[string][]string {
		return map[string][]string{`Runtime\PS\Test\Strings`: {"probe_len"}}
	})
	t.Cleanup(func() { rt.SetAreaMembers(nil) })

	cases := []struct {
		name string
		want string
		ok   bool
	}{
		{`Runtime\PS\Test\Strings\probe_len`, "called", true},
		{`runtime\ps\TEST\strings\PROBE_LEN`, "called", true},
		{`Runtime\PS\Test\Arrays\probe_len`, "", false},
		{`Runtime\Go\Test\Strings\probe_len`, "", false},
		{`Other\Strings\probe_len`, "", false},
	}
	for _, tc := range cases {
		got, err := callArea(t, `<?php echo `+tc.name+`();`)
		if tc.ok {
			if err != nil {
				t.Errorf("%s raised %v, want the resolved function", tc.name, err)
				continue
			}
			if got != tc.want {
				t.Errorf("%s = %q, want %q", tc.name, got, tc.want)
			}
			continue
		}
		if err == nil {
			t.Errorf("%s resolved to %q, want a refused name", tc.name, got)
		}
	}
}

// TestAreaName covers the spelling a class answers to in its area, including
// the folded near-match that keeps DateTime out of Runtime\PX\Datetime.
func TestAreaName(t *testing.T) {
	t.Parallel()
	cases := []struct {
		area  string
		class string
		want  string
	}{
		{`Runtime\PS\Database`, "Database", `Runtime\PS\Database`},
		{`Runtime\PS\Database`, `Database\Migrate`, `Runtime\PS\Database\Migrate`},
		{`Runtime\PS\Auth`, `Auth\Storage\PasswordFile`, `Runtime\PS\Auth\Storage\PasswordFile`},
		{`Runtime\PS\Core\SharedMemory`, "SharedMemory", `Runtime\PS\Core\SharedMemory`},
		{`Runtime\PS\Core\JSON`, `JSON\Encoder`, `Runtime\PS\Core\JSON\Encoder`},
		{`Runtime\PS\Exceptions`, "RuntimeException", `Runtime\PS\Exceptions\RuntimeException`},
		{`Runtime\PS\Router`, `Runtime\Router`, `Runtime\PS\Router`},
		{`Runtime\PX\Datetime`, "DateTime", `Runtime\PX\Datetime\DateTime`},
	}
	for _, tc := range cases {
		if got := rt.AreaName(tc.area, tc.class); got != tc.want {
			t.Errorf("AreaName(%q, %q) = %q, want %q", tc.area, tc.class, got, tc.want)
		}
	}
}

// TestSetAreaClasses covers the class a qualified name resolves to: the area
// must install the class, the match ignores case; a name outside `Runtime\PS`,
// `Runtime\PX` never reaches the source.
func TestSetAreaClasses(t *testing.T) {
	rt.SetAreaClasses(func() map[string][]string {
		return map[string][]string{`Runtime\PS\Test\Store`: {"Store", `Store\Entry`}}
	})
	t.Cleanup(func() { rt.SetAreaClasses(nil) })

	r := mustNew(t, nil, rt.Options{})
	for name := range map[string]bool{"Store": true, `Store\Entry`: true} {
		r.RegisterConstructor(name, func() string { return name })
	}

	cases := []struct {
		name string
		ok   bool
	}{
		{`Runtime\PS\Test\Store`, true},
		{`runtime\ps\test\STORE\entry`, true},
		{`Runtime\PS\Test\Store\Missing`, false},
		{`Runtime\Go\Test\Store`, false},
	}
	for _, tc := range cases {
		ok, err := r.ClassExists(tc.name, false)
		if err != nil {
			t.Fatalf("ClassExists(%q): %v", tc.name, err)
		}
		if ok != tc.ok {
			t.Errorf("ClassExists(%q) = %v, want %v", tc.name, ok, tc.ok)
		}
	}
}
