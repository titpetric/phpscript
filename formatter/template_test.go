package formatter_test

import (
	"strings"
	"testing"

	"github.com/titpetric/phpscript/formatter"
)

// TestAlignTemplate covers the re-indent a template's lines take while their
// contents stay put: class, function and tag nesting, unknown markup, trailing
// blanks, the go runtime spelling and a second pass.
func TestAlignTemplate(t *testing.T) {
	t.Parallel()

	t.Run("nests function and tags", func(t *testing.T) {
		t.Parallel()
		in := strings.Join([]string{
			"<?php",
			"class Page {",
			"\tfunction rows($items) {",
			"\t\t?>",
			"\t\t<ul>",
			"\t\t<?php foreach ($items as $item) { ?>",
			"\t\t<li><?php echo $item; ?></li>",
			"\t\t<?php } ?>",
			"\t\t</ul>",
			"\t\t<?php",
			"\t}",
			"}",
			"",
		}, "\n")
		want := strings.Join([]string{
			"<?php",
			"class Page {",
			"\tfunction rows($items) {",
			"\t\t?>",
			"\t\t<ul>",
			"\t\t<?php foreach ($items as $item) { ?>",
			"\t\t\t<li><?php echo $item; ?></li>",
			"\t\t<?php } ?>",
			"\t\t</ul>",
			"\t\t<?php",
			"\t}",
			"}",
			"",
		}, "\n")
		out, err := formatter.Source(in)
		if err != nil {
			t.Fatal(err)
		}
		if out != want {
			t.Fatalf("Source:\n%s\nwant:\n%s", out, want)
		}
	})

	t.Run("keeps unknown markup flat", func(t *testing.T) {
		t.Parallel()
		in := strings.Join([]string{
			"<?php",
			"function f() {",
			"\t?>",
			"<widget>",
			"<x>text</x>",
			"</widget>",
			"<?php",
			"}",
			"<p><?php echo 1; ?></p>",
			"",
		}, "\n")
		want := strings.Join([]string{
			"<?php",
			"function f() {",
			"\t?>",
			"\t<widget>",
			"\t<x>text</x>",
			"\t</widget>",
			"\t<?php",
			"}",
			"<p><?php echo 1; ?></p>",
			"",
		}, "\n")
		out, err := formatter.Source(in)
		if err != nil {
			t.Fatal(err)
		}
		if out != want {
			t.Fatalf("Source:\n%s\nwant:\n%s", out, want)
		}
	})

	t.Run("keeps contents", func(t *testing.T) {
		t.Parallel()
		in := "<?php\nfunction f() {\n  ?>  \n<div>\ntext  with  spaces\n</div>\n<?php\n}\n<p><?php echo 1; ?></p>\n"
		out, err := formatter.Source(in)
		if err != nil {
			t.Fatal(err)
		}
		inLines := strings.Split(in, "\n")
		outLines := strings.Split(out, "\n")
		if len(inLines) != len(outLines) {
			t.Fatalf("line count changed: %d to %d", len(inLines), len(outLines))
		}
		for i := range inLines {
			if strings.TrimSpace(inLines[i]) != strings.TrimSpace(outLines[i]) {
				t.Errorf("line %d changed: %q to %q", i+1, inLines[i], outLines[i])
			}
		}
	})

	t.Run("drops trailing blanks", func(t *testing.T) {
		t.Parallel()
		in := "<?php\nfunction f() {\n\t?>\n\t<div><?php echo $x; ?></div>\n\t<?php\n}\n\n\n"
		want := "<?php\nfunction f() {\n\t?>\n\t<div><?php echo $x; ?></div>\n\t<?php\n}\n"
		out, err := formatter.Source(in)
		if err != nil {
			t.Fatal(err)
		}
		if out != want {
			t.Fatalf("Source kept trailing blanks:\n%q\nwant:\n%q", out, want)
		}
	})

	t.Run("spells go runtime code", func(t *testing.T) {
		t.Parallel()
		in := "<?php\nimport \"net/http\";\n$r->URL->Path;\n$server = new Server;\n\n$server->run();\n<p><?php echo 1; ?></p>\n"
		want := "<?php\nimport \"net/http\"\n$r->url->path\n$server = new Server\n$server->run()\n<p><?php echo 1; ?></p>\n"
		out, err := formatter.Source(in)
		if err != nil {
			t.Fatal(err)
		}
		if out != want {
			t.Fatalf("Source:\n%q\nwant:\n%q", out, want)
		}
	})

	t.Run("is idempotent", func(t *testing.T) {
		t.Parallel()
		in := "<?php\nfunction f() {\n\t?>\n\t<ul>\n\t<?php if ($ok) { ?>\n\t<li>x</li>\n\t<?php } ?>\n\t</ul>\n\t<?php\n}\n"
		once, err := formatter.Source(in)
		if err != nil {
			t.Fatal(err)
		}
		twice, err := formatter.Source(once)
		if err != nil {
			t.Fatal(err)
		}
		if twice != once {
			t.Fatalf("aligning twice changed the file:\n%s\nwant:\n%s", twice, once)
		}
	})
}
