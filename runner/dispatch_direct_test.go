package runner_test

import (
	"errors"
	"net/http/httptest"
	"strings"
	"testing"

	rt "github.com/titpetric/phpscript/runner"
)

type directTestWriter struct {
	strings.Builder
	stringWrites int
}

func (w *directTestWriter) WriteString(s string) (int, error) {
	w.stringWrites++
	return w.Builder.WriteString(s)
}

func TestDirectGoMethod(t *testing.T) {
	t.Parallel()

	t.Run("path value", func(t *testing.T) {
		request := httptest.NewRequest("GET", "/users/42?name=tit", nil)
		request.SetPathValue("id", "42")

		out, err := runGlobals(t, map[string]any{"request": request}, `<?php echo $request->path_value("id");`)
		if err != nil {
			t.Fatalf("path_value: %v", err)
		}
		if out != "42" {
			t.Errorf("path_value = %q, want the path segment", out)
		}

		out, err = runGlobals(t, map[string]any{"request": request}, `<?php echo $request->path_value();`)
		if err != nil {
			t.Fatalf("path_value(): %v", err)
		}
		if out != "" {
			t.Errorf("path_value() = %q, want the empty string", out)
		}

		_, err = runGlobals(t, map[string]any{"request": request}, `<?php $request->path_value("id", "extra");`)
		if err == nil {
			t.Fatal("an extra argument raised nothing")
		}
		var count *rt.ArgumentCountError
		if !errors.As(err, &count) || count.Name != "path_value" {
			t.Errorf("extra argument raised %v, want a named ArgumentCountError", err)
		}
	})

	t.Run("query get", func(t *testing.T) {
		request := httptest.NewRequest("GET", "/users/42?name=tit", nil)
		query := request.URL.Query()

		out, err := runGlobals(t, map[string]any{"query": query}, `<?php echo $query->get("name");`)
		if err != nil {
			t.Fatalf("query get: %v", err)
		}
		if out != "tit" {
			t.Errorf("query get = %q, want the parameter", out)
		}
	})

	t.Run("typed writer", func(t *testing.T) {
		writer := &directTestWriter{}
		out, err := runGlobals(t, map[string]any{"writer": writer}, `<?php echo $writer->write("hello");`)
		if err != nil {
			t.Fatalf("write: %v", err)
		}
		if out != "5" {
			t.Errorf("write = %q, want the count the writer reported", out)
		}
		if writer.stringWrites != 1 {
			t.Errorf("stringWrites = %d, want the write through io.StringWriter", writer.stringWrites)
		}

		_, err = runGlobals(t, map[string]any{"writer": writer}, `<?php $writer->write(7);`)
		if err == nil {
			t.Fatal("write(7) raised nothing")
		}
		var mismatch *rt.TypeError
		if !errors.As(err, &mismatch) {
			t.Errorf("write(7) raised %v, want the reflect path's TypeError", err)
		}
	})
}
