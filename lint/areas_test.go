package lint_test

import (
	"testing"

	"github.com/titpetric/phpscript/lint"
)

// TestFileAcceptsNamesAnImportedAreaBinds covers the names an opt-in area
// installs: a call, or a class, under an imported area resolves, in the go
// spelling and in the php spelling. The same name under an unimported area is
// the finding the check exists for.
func TestFileAcceptsNamesAnImportedAreaBinds(t *testing.T) {
	t.Parallel()
	for _, test := range []struct {
		name string
		src  string
		want int
	}{
		{
			name: "the go spelling of the import",
			src:  "<?php\nuse Runtime\\Go;\nimport \"strings\";\necho strings.ToUpper(\"a\");\n",
		},
		{
			name: "the php spelling of the same area",
			src:  "<?php\nuse Runtime\\Go\\Strings;\necho Strings\\ToUpper(\"a\");\n",
		},
		{
			name: "a qualified call under the imported area",
			src:  "<?php\nuse Runtime\\Go\\Strings;\necho Runtime\\Go\\Strings\\ToUpper(\"a\");\n",
		},
		{
			name: "a class the area installs",
			src:  "<?php\nuse Runtime\\Go;\nimport \"net/http\";\n$r = new http.Request;\n",
		},
		{
			name: "a name under an area nothing imports",
			src:  "<?php\necho Runtime\\Go\\Strings\\ToUpper(\"a\");\n",
			want: 1,
		},
		{
			name: "a name no area binds",
			src:  "<?php\nuse Runtime\\Go\\Strings;\necho Strings\\Nothing(\"a\");\n",
			want: 1,
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			diags, err := lint.File("areas.php", test.src)
			if err != nil {
				t.Fatalf("File returned an error: %v", err)
			}
			if len(diags) != test.want {
				t.Errorf("got %d diagnostics, want %d: %+v", len(diags), test.want, diags)
			}
		})
	}
}

// TestProgramAreasReadsInstallersOnly covers what counts as an area: a php
// namespace no installer answers for is the registry's business and builds no
// runtime.
func TestProgramAreasReadsInstallersOnly(t *testing.T) {
	t.Parallel()
	for _, test := range []struct {
		name string
		src  string
		want int
	}{
		{
			name: "an installer namespace builds its runtime",
			src:  "<?php\nuse Runtime\\Go\\Strings;\necho Strings\\ToUpper(\"a\");\n",
		},
		{
			name: "a php namespace builds no runtime",
			src:  "<?php\nuse App\\Models\\User;\necho User::load();\n",
			want: 1,
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			diags, err := lint.File("areas.php", test.src)
			if err != nil {
				t.Fatal(err)
			}
			if len(diags) != test.want {
				t.Errorf("got %d diagnostics, want %d: %+v", len(diags), test.want, diags)
			}
		})
	}
}
