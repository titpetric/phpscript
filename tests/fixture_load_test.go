package tests_test

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"

	harness "github.com/titpetric/phpscript/tests"
)

// TestParseGolden covers the second fixture form: a _test.php body php can run
// where it lies, and the _test.txt beside it. ParseGolden takes both as they
// are, with CRLF normalised so a file checked out on Windows compares equal,
// and the trailing newlines of the expected output dropped.
func TestParseGolden(t *testing.T) {
	fx := harness.ParseGolden(
		[]byte("<?php\r\necho \"ok\";\r\n"),
		[]byte("ok\r\n\n"),
		filepath.FromSlash("fixtures/area/echo_test.php"),
	)

	if fx.Name != "echo" {
		t.Errorf("Name = %q, want \"echo\"", fx.Name)
	}
	if want := "<?php\necho \"ok\";\n"; fx.PHP != want {
		t.Errorf("PHP = %q, want %q", fx.PHP, want)
	}
	if fx.Expected != "ok" {
		t.Errorf("Expected = %q, want \"ok\"", fx.Expected)
	}
	if want := filepath.FromSlash("fixtures/area/echo_test.php"); fx.Path != want {
		t.Errorf("Path = %q, want %q", fx.Path, want)
	}
}

// TestFindFixtures covers discovery on a real tree and over an fs.FS: both
// fixture forms, in path order, leaving out a _test.php whose expected output
// is missing. A path ending in /... walks the subdirectories; a plain path
// reads only the named directory.
func TestFindFixtures(t *testing.T) {
	tree := writeTree(t,
		"doc.phpt", "name: doc\ndescription: a document\n---\n<?php echo \"ok\";\n---\nok",
		"body_test.php", "<?php echo \"ok\";\n",
		"body_test.txt", "ok\n",
		// A body whose expected output is missing stays an ordinary php file
		// in the tree; the finder skips it.
		"loose_test.php", "<?php echo \"loose\";\n",
		"nested/deep.phpt", "name: deep\ndescription: a nested document\n---\n<?php echo \"ok\";\n---\nok",
	)

	t.Run("disk", func(t *testing.T) {
		flat, err := harness.FindFixtures([]string{tree})
		if err != nil {
			t.Fatal(err)
		}
		if got, want := fixtureNames(flat), []string{"body", "doc"}; !reflect.DeepEqual(got, want) {
			t.Errorf("FindFixtures(dir) = %v, want %v", got, want)
		}

		deep, err := harness.FindFixtures([]string{filepath.Join(tree, "...")})
		if err != nil {
			t.Fatal(err)
		}
		if got, want := fixtureNames(deep), []string{"body", "deep", "doc"}; !reflect.DeepEqual(got, want) {
			t.Errorf("FindFixtures(dir/...) = %v, want %v", got, want)
		}

		one, err := harness.FindFixtures([]string{filepath.Join(tree, "doc.phpt")})
		if err != nil {
			t.Fatal(err)
		}
		if got, want := fixtureNames(one), []string{"doc"}; !reflect.DeepEqual(got, want) {
			t.Errorf("FindFixtures(file) = %v, want %v", got, want)
		}
	})

	t.Run("fs", func(t *testing.T) {
		fsys := os.DirFS(tree)

		flat, err := harness.FindFixturesFS(fsys, []string{"."})
		if err != nil {
			t.Fatal(err)
		}
		if got, want := fixtureNames(flat), []string{"body", "doc"}; !reflect.DeepEqual(got, want) {
			t.Errorf("FindFixturesFS(.) = %v, want %v", got, want)
		}

		deep, err := harness.FindFixturesFS(fsys, []string{"nested/..."})
		if err != nil {
			t.Fatal(err)
		}
		if got, want := fixtureNames(deep), []string{"deep"}; !reflect.DeepEqual(got, want) {
			t.Errorf("FindFixturesFS(nested/...) = %v, want %v", got, want)
		}

		one, err := harness.FindFixturesFS(fsys, []string{"doc.phpt"})
		if err != nil {
			t.Fatal(err)
		}
		if got, want := fixtureNames(one), []string{"doc"}; !reflect.DeepEqual(got, want) {
			t.Errorf("FindFixturesFS(file) = %v, want %v", got, want)
		}
	})
}
