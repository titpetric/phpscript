package bindings

import (
	"encoding/json"

	"github.com/titpetric/phpscript/runner"
	"github.com/titpetric/phpscript/stdlib/go/gobind"
)

func init() {
	runner.RegisterNamespace(gobind.Namespace("encoding/json"), func(rt *runner.Runtime) {
		gobind.For("encoding/json").
			// Runtime\Go\Encoding\JSON\Marshal returns the go JSON encoding of $v.
			Bind("Marshal", json.Marshal).
			// Runtime\Go\Encoding\JSON\Unmarshal decodes $data into $v.
			Bind("Unmarshal", json.Unmarshal).
			// Runtime\Go\Encoding\JSON\Valid reports whether $data is valid JSON.
			Bind("Valid", json.Valid).
			// Runtime\Go\Encoding\JSON\NewEncoder returns an encoder writing to $w.
			Bind("NewEncoder", json.NewEncoder).
			// Runtime\Go\Encoding\JSON\NewDecoder returns a decoder reading $reader.
			Bind("NewDecoder", json.NewDecoder).
			Register(rt)
	})
}
