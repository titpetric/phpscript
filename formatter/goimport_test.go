package formatter_test

import (
	"strings"
	"testing"

	"github.com/titpetric/phpscript/formatter"
)

func TestGoImportKeepsItsSpelling(t *testing.T) {
	t.Parallel()
	in := "<?php\n\nimport \"net/http\";\nimport \"encoding/json\";\n\n$req = http.NewRequest(\"GET\", $url);\n$body = json.Marshal($req);\necho http.StatusOK;\n$rows = make([]http.Request, 2);\n$one = new http.Request;\n"
	want := "<?php\n\nimport \"net/http\"\nimport \"encoding/json\"\n\n$req = http.NewRequest(\"GET\", $url)\n$body = json.Marshal($req)\necho http.StatusOK\n$rows = make([]http.Request, 2)\n$one = new http.Request\n"
	out, err := formatter.Source(in)
	if err != nil {
		t.Fatal(err)
	}
	if out != want {
		t.Fatalf("formatting a go import produced:\n%s\nwant:\n%s", out, want)
	}
}

func TestGoCompositeLiteralsKeepTheirSpelling(t *testing.T) {
	t.Parallel()
	in := "<?php\n\nimport \"fmt\";\n\n$list = [1, 2, 3];\n$user = {\"name\": \"ada\"};\n$names = []string{\"ada\"};\n$ages = map[string]int{\"ada\": 36};\n$empty = [];\n$none = {};\n"
	want := "<?php\n\nimport \"fmt\"\n\n$list = [1, 2, 3]\n$user = {\"name\": \"ada\"}\n$names = []string{\"ada\"}\n$ages = map[string]int{\"ada\": 36}\n$empty = []\n$none = {}\n"
	out, err := formatter.Source(in)
	if err != nil {
		t.Fatal(err)
	}
	if out != want {
		t.Fatalf("formatting a go literal produced:\n%s\nwant:\n%s", out, want)
	}
}

func TestGoRuntimeFileFormats(t *testing.T) {
	t.Parallel()
	in := "<?php\n\nimport \"net/http\";\nimport \"fmt\";\n\n$m = {\n\t\"a\": 1,\n\t\"b\": 2,\n\t\"c\": 3,\n};\n$rows = [][]string{[\"a\"]};\necho http.StatusOK;\n"
	want := "<?php\n\nimport \"net/http\"\nimport \"fmt\"\n\n$m = {\n\t\"a\": 1,\n\t\"b\": 2,\n\t\"c\": 3,\n}\n$rows = [][]string{[\"a\"]}\necho http.StatusOK\n"
	out, err := formatter.Source(in)
	if err != nil {
		t.Fatal(err)
	}
	if out != want {
		t.Fatalf("formatting a go runtime file produced:\n%s\nwant:\n%s", out, want)
	}
}

func TestGoInferredLiteralPrintsItsInnerType(t *testing.T) {
	t.Parallel()
	in := "<?php\n\nimport \"fmt\";\n\n$grid = [][]{{\"a\"}};\n"
	out, err := formatter.Source(in)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, `$grid = [][]{[]{"a"}}`) {
		t.Fatalf("the inferred literal printed as:\n%s", out)
	}
	again, err := formatter.Source(out)
	if err != nil || again != out {
		t.Fatalf("inferred literal is not idempotent: %v\nfirst: %q\nsecond: %q", err, out, again)
	}
}

func TestGoPointerOperatorsKeepTheirSpelling(t *testing.T) {
	t.Parallel()
	in := "<?php\n\nimport \"fmt\";\n\n$p = &$a;\n$v = *$p;\n*$p = 2;\n"
	want := "<?php\n\nimport \"fmt\"\n\n$p = &$a\n$v = *$p\n*$p = 2\n"
	out, err := formatter.Source(in)
	if err != nil {
		t.Fatal(err)
	}
	if out != want {
		t.Fatalf("formatting a go pointer produced:\n%s\nwant:\n%s", out, want)
	}
}

func TestGoConversionPrintsItsType(t *testing.T) {
	t.Parallel()
	in := "<?php\n\nimport \"fmt\";\n\nvar_dump(-int8(-128));\nvar_dump(uint8(-1));\nvar_dump(float32(0.5));\n"
	want := "<?php\n\nimport \"fmt\"\n\nvar_dump(-int8(-128))\nvar_dump(uint8(255))\nvar_dump(float32(0.5))\n"
	out, err := formatter.Source(in)
	if err != nil {
		t.Fatal(err)
	}
	if out != want {
		t.Fatalf("formatting a go conversion produced:\n%s\nwant:\n%s", out, want)
	}
}

func TestGoImportShortensTheAreaName(t *testing.T) {
	t.Parallel()
	in := "<?php\n\nimport \"strings\";\n\necho Runtime\\Go\\Strings\\ToUpper(\"a\");\n"
	out, err := formatter.Source(in)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, "strings.ToUpper(\"a\")") {
		t.Fatalf("the area name did not print as the import bound it:\n%s", out)
	}
}
