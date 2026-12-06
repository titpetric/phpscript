package toolchain_test

import (
	"path/filepath"
	"reflect"
	"testing"

	pkg "github.com/titpetric/phpscript/toolchain"
)

func TestCommandArgs(t *testing.T) {
	t.Parallel()
	cases := []struct{ in, want []string }{
		{[]string{"/usr/local/bin/phpx-test", "--matrix", "x"}, []string{"/usr/local/bin/phpx-test", "test", "--matrix", "x"}},
		{[]string{"phpscript-test", "test", "--matrix"}, []string{"phpscript-test", "test", "--matrix"}},
		{[]string{"phpscript-test"}, []string{"phpscript-test", "test"}},
		{[]string{"phpx-gen.exe", "a"}, []string{"phpx-gen.exe", "gen", "a"}},
		{[]string{"phpx", "run", "x.php"}, []string{"phpx", "run", "x.php"}},
		{[]string{"phpscript-linux-amd64", "run"}, []string{"phpscript-linux-amd64", "run"}},
		{nil, nil},
	}
	for _, tc := range cases {
		if got := pkg.CommandArgs(tc.in); !reflect.DeepEqual(got, tc.want) {
			t.Errorf("CommandArgs(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

func TestCoverDir(t *testing.T) {
	t.Parallel()
	if got, want := pkg.CoverDir("/bin/phpx-test"), filepath.Join("cover", "phpx-test"); got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestBuiltWithCover(t *testing.T) {
	t.Parallel()
	// go test builds the test binary without -cover unless the command line
	// names it; either answer is valid, and the call must not panic.
	_ = pkg.BuiltWithCover()
}

func TestCoverRelaunchWithoutCoverBuild(t *testing.T) {
	if pkg.BuiltWithCover() {
		// The relaunch execs this binary, which would rerun the suite.
		t.Skip("the test binary is a cover build")
	}
	t.Setenv("GOCOVERDIR", "")
	pkg.CoverRelaunch() // a plain test binary returns
}
