package formatter_test

import (
	"strings"
	"testing"

	"github.com/titpetric/phpscript/formatter"
)

// TestGoStyle covers the go runtime spelling a template's code lines take:
// no trailing semicolons and member names in lowerCamelCase, with a multi-line
// block comment left alone.
func TestGoStyle(t *testing.T) {
	t.Parallel()

	t.Run("spells a code line", func(t *testing.T) {
		t.Parallel()
		in := strings.Join([]string{
			"<?php",
			`import "net/http";`,
			"$server = new Server;",
			`$r->URL->Query()->Get("name");`,
			"return;",
			"break;",
			"function hello() {",
			"} while ($x);",
			"});",
			"public $name;",
			`echo "a;->b";`,
			`$s = "x;";`,
			"$x = 1; // note",
			"$x = 1; /* note */",
			"?>",
			"<p><?php echo 1; ?></p>",
			"",
		}, "\n")
		want := strings.Join([]string{
			"<?php",
			`import "net/http"`,
			"$server = new Server",
			`$r->url->query()->get("name")`,
			"return",
			"break",
			"function hello() {",
			"} while ($x);",
			"})",
			"public $name;",
			`echo "a;->b"`,
			`$s = "x;"`,
			"$x = 1 // note",
			"$x = 1 /* note */",
			"?>",
			"<p><?php echo 1; ?></p>",
			"",
		}, "\n")
		out, err := formatter.Source(in)
		if err != nil {
			t.Fatal(err)
		}
		if out != want {
			t.Fatalf("Source:\n%q\nwant:\n%q", out, want)
		}
	})

	t.Run("keeps a block comment", func(t *testing.T) {
		t.Parallel()
		in := "<?php\nimport \"net/http\";\n/* a;\nb; */\n?>\n<p><?php echo 1; ?></p>\n"
		want := "<?php\nimport \"net/http\"\n/* a;\nb; */\n?>\n<p><?php echo 1; ?></p>\n"
		out, err := formatter.Source(in)
		if err != nil {
			t.Fatal(err)
		}
		if out != want {
			t.Fatalf("Source:\n%q\nwant:\n%q", out, want)
		}
	})
}
