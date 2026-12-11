package ps_test

import (
	"bytes"
	"io"
	"strings"
	"testing"

	"github.com/titpetric/phpscript/internal/testutil"
	"github.com/titpetric/phpscript/model"
	"github.com/titpetric/phpscript/parser"
	"github.com/titpetric/phpscript/runner"
	"github.com/titpetric/phpscript/stdlib"
	core "github.com/titpetric/phpscript/stdlib/ps"
)

func runPHP(t *testing.T, src string) string {
	t.Helper()
	program, err := parser.Parse(src)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	var out strings.Builder
	rt := testutil.Runtime(t, &out, runner.Options{})
	stdlib.Register(rt)
	if err := rt.Run(program); err != nil {
		t.Fatalf("run: %v", err)
	}
	return out.String()
}

func TestNoJSONFlagConstants(t *testing.T) {
	t.Parallel()
	rt := testutil.Runtime(t, io.Discard, runner.Options{})
	stdlib.Register(rt)
	for name := range rt.DefinedConstants() {
		if strings.HasPrefix(name, "JSON_") {
			t.Fatalf("%s is registered: json_encode has one encoding and no flags. See docs/design.md.", name)
		}
	}
}

func TestJSONEncodeIgnoresFlags(t *testing.T) {
	t.Parallel()
	tests := []string{
		`json_encode(array("a" => 1))`,
		`json_encode(array("a" => 1), 128)`,
		`json_encode(array("a" => 1), 0)`,
	}
	for _, call := range tests {
		t.Run(call, func(t *testing.T) {
			if got := runPHP(t, "<?php echo "+call+";"); got != `{"a":1}` {
				t.Fatalf("got %q, want %q", got, `{"a":1}`)
			}
		})
	}
}

func TestJSONFlagConstantThrows(t *testing.T) {
	t.Parallel()
	got := runPHP(t, `<?php try { echo json_encode(array(1), JSON_PRETTY_PRINT); } catch (Exception $e) { echo $e->getMessage(); }`)
	if want := `Undefined constant "JSON_PRETTY_PRINT"`; got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestJSONEncodeDoesNotEscapeSlashes(t *testing.T) {
	t.Parallel()
	got := runPHP(t, `<?php echo json_encode(array("path" => "a/b"));`)
	if want := `{"path":"a\/b"}`; got == want {
		t.Fatalf("got php's escaped form %q; this runtime writes the slash as itself", got)
	}
	if want := `{"path":"a/b"}`; got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestJSONEncoder(t *testing.T) {
	t.Parallel()
	var out bytes.Buffer
	enc, err := core.NewJSONEncoder(&out)
	if err != nil {
		t.Fatalf("NewJSONEncoder: %v", err)
	}

	list := model.NewArray()
	list.Append(int64(1))
	list.Append("two")
	if err := enc.Encode(list); err != nil {
		t.Fatalf("Encode: %v", err)
	}
	if got, want := out.String(), "[1,\"two\"]\n"; got != want {
		t.Errorf("a list array encoded to %q, want %q", got, want)
	}

	if _, err := core.NewJSONEncoder(nil); err == nil {
		t.Error("NewJSONEncoder(nil) built an encoder over no stream")
	}
}

func TestJSONEncoder_Encode(t *testing.T) {
	t.Parallel()
	var out bytes.Buffer
	enc, err := core.NewJSONEncoder(&out)
	if err != nil {
		t.Fatalf("NewJSONEncoder: %v", err)
	}

	row := model.NewArray()
	row.Set("zebra", int64(1))
	row.Set("apple", int64(2))
	if err := enc.Encode(row); err != nil {
		t.Fatalf("Encode: %v", err)
	}
	if err := enc.Encode("tail"); err != nil {
		t.Fatalf("Encode: %v", err)
	}

	want := "{\"zebra\":1,\"apple\":2}\n\"tail\"\n"
	if got := out.String(); got != want {
		t.Errorf("the stream reads %q, want %q", got, want)
	}
}

func TestJSONEncoder_SetIndent(t *testing.T) {
	t.Parallel()
	var out bytes.Buffer
	enc, err := core.NewJSONEncoder(&out)
	if err != nil {
		t.Fatalf("NewJSONEncoder: %v", err)
	}

	row := model.NewArray()
	row.Set("a", int64(1))

	enc.SetIndent("", "  ")
	if err := enc.Encode(row); err != nil {
		t.Fatalf("Encode: %v", err)
	}
	if got, want := out.String(), "{\n  \"a\": 1\n}\n"; got != want {
		t.Errorf("the indented form is %q, want %q", got, want)
	}

	out.Reset()
	enc.SetIndent("", "")
	if err := enc.Encode(row); err != nil {
		t.Fatalf("Encode: %v", err)
	}
	if got, want := out.String(), "{\"a\":1}\n"; got != want {
		t.Errorf("two empty strings left %q, want %q", got, want)
	}
}

func TestJSONDecoder(t *testing.T) {
	t.Parallel()
	dec, err := core.NewJSONDecoder(strings.NewReader(`[7, 7.5, "x", true, null]`))
	if err != nil {
		t.Fatalf("NewJSONDecoder: %v", err)
	}

	value, err := dec.Decode()
	if err != nil {
		t.Fatalf("Decode: %v", err)
	}
	items, ok := value.([]any)
	if !ok {
		t.Fatalf("a JSON array decoded to %T, want []any", value)
	}
	want := []any{int64(7), 7.5, "x", true, nil}
	if len(items) != len(want) {
		t.Fatalf("decoded %d items, want %d", len(items), len(want))
	}
	for i, value := range want {
		if items[i] != value {
			t.Errorf("item %d is %#v, want %#v", i, items[i], value)
		}
	}

	if _, err := core.NewJSONDecoder(nil); err == nil {
		t.Error("NewJSONDecoder(nil) built a decoder over no stream")
	}
}

func TestJSONDecoder_Decode(t *testing.T) {
	t.Parallel()
	dec, err := core.NewJSONDecoder(strings.NewReader(`{"zebra":1,"apple":{"deep":2}}`))
	if err != nil {
		t.Fatalf("NewJSONDecoder: %v", err)
	}

	value, err := dec.Decode()
	if err != nil {
		t.Fatalf("Decode: %v", err)
	}
	array, ok := value.(*model.Array)
	if !ok {
		t.Fatalf("a JSON object decoded to %T, want *model.Array", value)
	}
	if got, want := array.Keys(), []any{"zebra", "apple"}; len(got) != 2 || got[0] != want[0] || got[1] != want[1] {
		t.Errorf("the keys decoded as %v, want %v", got, want)
	}

	nested, _ := array.Get("apple")
	inner, ok := nested.(*model.Array)
	if !ok {
		t.Fatalf("the nested object decoded to %T, want *model.Array", nested)
	}
	if got, _ := inner.Get("deep"); got != int64(2) {
		t.Errorf("the nested value is %#v, want int64(2)", got)
	}
}

func TestJSONDecoder_More(t *testing.T) {
	t.Parallel()
	dec, err := core.NewJSONDecoder(strings.NewReader("null\n{\"a\":1}\n"))
	if err != nil {
		t.Fatalf("NewJSONDecoder: %v", err)
	}

	var decoded int
	for dec.More() {
		if _, err := dec.Decode(); err != nil {
			t.Fatalf("Decode: %v", err)
		}
		decoded++
	}
	if decoded != 2 {
		t.Errorf("the loop read %d values, want 2", decoded)
	}
	if dec.More() {
		t.Error("More() stayed true at the end of the stream")
	}
}

func TestJSONEncodeDecode(t *testing.T) {
	t.Parallel()
	encoded, err := core.JSONEncode(map[string]any{"a": []any{int64(1), true}})
	if err != nil || encoded != `{"a":[1,true]}` {
		t.Fatalf("JSONEncode = %q, %v", encoded, err)
	}
	if _, err := core.JSONDecode(`{"a":[1,true]}`); err != nil {
		t.Fatalf("JSONDecode: %v", err)
	}
	if _, err := core.JSONDecode(`{`); err == nil {
		t.Fatal("JSONDecode accepted a truncated document")
	}
}
