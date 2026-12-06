package list_test

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/titpetric/phpscript/cmd/phpscript/helpdocs"
	pkg "github.com/titpetric/phpscript/cmd/phpscript/list"
	"github.com/titpetric/phpscript/config"
	"github.com/titpetric/phpscript/internal/apidoc"
	"github.com/titpetric/phpscript/runner"
)

// TestRun covers the exported entry point across every listing it selects: the
// default path table, the bindings and classes of this build, the parsed API,
// their JSON forms, and the refusals that keep the modes apart.
func TestRun(t *testing.T) {
	t.Run("lists paths", func(t *testing.T) {
		dir := t.TempDir()
		source := "<?php\n// @route GET /hello\nclass Greeter {}\n"
		if err := os.WriteFile(filepath.Join(dir, "hello.php"), []byte(source), 0o644); err != nil {
			t.Fatal(err)
		}

		out, err := runOut(t, []string{dir}, false, false, false, false)
		if err != nil {
			t.Fatalf("Run: %v", err)
		}
		for _, want := range []string{"Route", "Filename", "Classes", "GET /hello", "hello.php", "Greeter"} {
			if !strings.Contains(out, want) {
				t.Errorf("output does not contain %q:\n%s", want, out)
			}
		}
	})

	// --bindings: the registered surface of this build, without a tree.
	t.Run("lists bindings", func(t *testing.T) {
		out, err := runOut(t, nil, true, false, false, false)
		if err != nil {
			t.Fatalf("Run: %v", err)
		}
		for _, want := range []string{"| Kind", "| function |", "| class    |", "| constant |", "fnmatch", "glob"} {
			if !strings.Contains(out, want) {
				t.Errorf("output does not contain %q", want)
			}
		}
	})

	// --bindings --json: the rows a generator renders into the go-imports page,
	// using the field names it reads.
	t.Run("lists bindings as json", func(t *testing.T) {
		out, err := runOut(t, nil, true, false, false, true)
		if err != nil {
			t.Fatalf("Run: %v", err)
		}

		var rows []map[string]any
		if err := json.Unmarshal([]byte(out), &rows); err != nil {
			t.Fatalf("decode: %v\n%s", err, out)
		}
		if len(rows) == 0 {
			t.Fatal("the listing holds no rows")
		}
		for _, key := range []string{"kind", "name", "signature", "area"} {
			if _, ok := rows[0][key]; !ok {
				t.Errorf("a row holds no %q field", key)
			}
		}

		var symbols []struct {
			Kind string `json:"kind"`
			Name string `json:"name"`
			Area string `json:"area"`
		}
		if err := json.Unmarshal([]byte(out), &symbols); err != nil {
			t.Fatalf("decode symbols: %v", err)
		}
		for _, s := range symbols {
			if s.Name == "strlen" && s.Kind == "function" && s.Area != "" {
				return
			}
		}
		t.Error("the listing omits strlen")
	})

	// --classes: the registered classes as PHP class definitions, the shape
	// `go doc` prints a Go type in. The arguments are class names and not
	// paths, and asking about one answers about one.
	t.Run("lists classes", func(t *testing.T) {
		out, err := runOut(t, []string{`HTTP\Client`}, false, true, false, false)
		if err != nil {
			t.Fatalf("Run: %v", err)
		}
		for _, want := range []string{
			`class HTTP\Client`,
			"[net/http.Client](https://pkg.go.dev/net/http#Client)",
			"public function get(string $url): object;",
		} {
			if !strings.Contains(out, want) {
				t.Errorf("output does not contain %q:\n%s", want, out)
			}
		}
		if strings.Contains(out, "class Database") {
			t.Error("a class nobody asked about is listed")
		}
	})

	// --classes --json: the class it renders the definition from, for a
	// generator that links each member in place of a block of PHP. Both
	// spellings of every symbol are present.
	t.Run("lists classes as json", func(t *testing.T) {
		out, err := runOut(t, []string{`HTTP\Mux`, "Exception"}, false, true, false, true)
		if err != nil {
			t.Fatalf("Run: %v", err)
		}

		var classes []apidoc.Class
		if err := json.Unmarshal([]byte(out), &classes); err != nil {
			t.Fatalf("decode: %v\n%s", err, out)
		}
		if len(classes) != 2 {
			t.Fatalf("decoded %d classes, want 2", len(classes))
		}

		mux, exception := classes[0], classes[1]
		if mux.Name != `HTTP\Mux` || exception.Name != "Exception" {
			t.Fatalf("names = %q and %q, want the two asked about", mux.Name, exception.Name)
		}
		if want := "github.com/titpetric/phpscript/stdlib/ps/http"; mux.Binds != want {
			t.Errorf("Binds = %q, want %q", mux.Binds, want)
		}
		if want := "net/http.ServeMux"; mux.Uses.Symbol() != want {
			t.Errorf("Uses = %q, want %q", mux.Uses.Symbol(), want)
		}
		if len(mux.Implements) != 1 || mux.Implements[0].Symbol() != "net/http.Handler" {
			t.Errorf("Implements = %v, want net/http.Handler", mux.Implements)
		}
		if len(mux.Methods) == 0 {
			t.Fatal("Methods is empty, want the bound type's methods")
		}
		for _, m := range mux.Methods {
			if m.GoName == "" {
				t.Errorf("method %q carries no Go name", m.Name)
			}
		}
		// Throwable is the one interface of this module a script names. The
		// citation holds both spellings.
		if len(exception.Implements) != 1 {
			t.Fatalf("Exception implements %d interfaces, want Throwable", len(exception.Implements))
		}
		if got, want := exception.Implements[0].PHP, "Throwable"; got != want {
			t.Errorf("PHP spelling = %q, want %q", got, want)
		}
		if got, want := exception.Implements[0].Symbol(), "github.com/titpetric/phpscript/runner.Throwable"; got != want {
			t.Errorf("Go symbol = %q, want %q", got, want)
		}
	})

	// --classes answers about the registered classes of this build. --api
	// lists the methods of a scanned tree. A caller that named both named one
	// by mistake.
	t.Run("rejects classes with api", func(t *testing.T) {
		out, err := runOut(t, nil, false, true, true, false)
		if err == nil {
			t.Fatal("Run returned nil error for --classes with --api")
		}
		if want := "list --classes takes no --api"; !strings.Contains(err.Error(), want) {
			t.Errorf("error = %q, want it to contain %q", err, want)
		}
		if out != "" {
			t.Errorf("wrote %q, want nothing", out)
		}
	})

	// The markdown table matches the table a redirected run writes. The single
	// assertion: os.Stdout receives it.
	t.Run("reports to stdout", func(t *testing.T) {
		dir := t.TempDir()
		source := "<?php\n// @route GET /hello\nclass Greeter {}\n"
		if err := os.WriteFile(filepath.Join(dir, "hello.php"), []byte(source), 0o644); err != nil {
			t.Fatal(err)
		}

		out, err := runOut(t, []string{dir}, false, false, false, false)
		if err != nil {
			t.Fatalf("Run: %v", err)
		}
		for _, want := range []string{"GET /hello", "hello.php", "Greeter"} {
			if !strings.Contains(out, want) {
				t.Errorf("stdout does not contain %q:\n%s", want, out)
			}
		}
	})

	// The two modes answer different questions. A caller that named both named
	// one by mistake. The error names the dropped mode.
	t.Run("rejects bindings with paths", func(t *testing.T) {
		out, err := runOut(t, []string{"."}, true, false, false, false)
		if err == nil {
			t.Fatal("Run returned nil error for --bindings with a path argument")
		}
		if want := "list --bindings takes no path arguments"; !strings.Contains(err.Error(), want) {
			t.Errorf("error = %q, want it to contain %q", err, want)
		}
		if out != "" {
			t.Errorf("wrote %q, want nothing", out)
		}
	})

	// --api: one table row per method, read from the parser.
	t.Run("lists api", func(t *testing.T) {
		dir := t.TempDir()
		source := "<?php\nnamespace App;\nclass Greeter {\n\t/** Says hello. */\n\tfunction hello(string $name): string {\n\t\treturn $name;\n\t}\n}\n"
		if err := os.WriteFile(filepath.Join(dir, "hello.php"), []byte(source), 0o644); err != nil {
			t.Fatal(err)
		}

		out, err := runOut(t, []string{dir}, false, false, true, false)
		if err != nil {
			t.Fatalf("Run: %v", err)
		}
		for _, want := range []string{"| Class", "| Member", "| Signature", "| Doc", `App\Greeter`, "hello", "hello(string $name): string", "Says hello."} {
			if !strings.Contains(out, want) {
				t.Errorf("output does not contain %q:\n%s", want, out)
			}
		}
	})

	// --api --json: the rows a template consumes.
	t.Run("lists api as json", func(t *testing.T) {
		dir := t.TempDir()
		source := "<?php\nnamespace App;\nclass Greeter {\n\tfunction hello(): string {\n\t\treturn \"hi\";\n\t}\n}\n"
		if err := os.WriteFile(filepath.Join(dir, "hello.php"), []byte(source), 0o644); err != nil {
			t.Fatal(err)
		}

		out, err := runOut(t, []string{dir}, false, false, true, true)
		if err != nil {
			t.Fatalf("Run: %v", err)
		}
		for _, want := range []string{`"class": "App\\Greeter"`, `"member": "hello"`, `"signature": "hello(): string"`} {
			if !strings.Contains(out, want) {
				t.Errorf("output does not contain %q:\n%s", want, out)
			}
		}
	})
}

// TestNewCommand covers the flag this command owns. --bindings switches the
// subject from a tree to the binary, and stays off by default. Absent that flag,
// `phpscript list` scans paths. The constructor takes the configuration and the global
// options; one signature covers all nine commands. This command reads neither;
// both arguments are nil here.
func TestNewCommand(t *testing.T) {
	t.Parallel()
	command := pkg.NewCommand(nil, nil)

	if command.Name != "list" {
		t.Errorf("Name = %q, want %q", command.Name, "list")
	}
	if command.Title != pkg.Name {
		t.Errorf("Title = %q, want %q", command.Title, pkg.Name)
	}
	if command.Bind == nil {
		t.Fatal("Bind is nil, want the --bindings flag")
	}

	set := helpdocs.NewFlagSet("list")
	command.Bind(set)
	flag := set.Lookup("bindings")
	if flag == nil {
		t.Fatal("--bindings is not bound")
	}
	if flag.DefValue != "false" {
		t.Errorf("--bindings default = %q, want false: a bare list scans paths", flag.DefValue)
	}
}

// TestRunRuntimeGo covers --runtime=go: the go names, no php functions.
func TestRunRuntimeGo(t *testing.T) {
	t.Parallel()
	cfg := config.Config{Runner: runner.Options{Runtime: runner.RuntimeGo}}
	command := pkg.NewCommand(&cfg, nil)
	set := helpdocs.NewFlagSet("list")
	command.Bind(set)
	if err := set.Set("bindings", "true"); err != nil {
		t.Fatal(err)
	}

	var err error
	out := captureStdout(t, func() {
		err = command.Run(context.Background(), nil)
	})
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	for _, want := range []string{`Runtime\Go\make`, `Runtime\Go\Strings\ToUpper`, `Runtime\Go\Net\HTTP\ServeMux`} {
		if !strings.Contains(out, want) {
			t.Errorf("output does not contain %q", want)
		}
	}
	if strings.Contains(out, "| function | strlen") {
		t.Error("the go listing holds a php function")
	}
}

// TestRunAreas covers --areas: the table names the areas, a namespace
// argument narrows it, JSON holds the rows, and mixing it with another
// listing fails.
func TestRunAreas(t *testing.T) {
	newCommand := func() (*helpdocs.FlagSet, func(context.Context, []string) error) {
		command := pkg.NewCommand(&config.Config{}, nil)
		set := helpdocs.NewFlagSet("list")
		command.Bind(set)
		if err := set.Set("areas", "true"); err != nil {
			t.Fatal(err)
		}
		return set, command.Run
	}

	set, run := newCommand()
	out := captureStdout(t, func() {
		if err := run(context.Background(), []string{`Runtime\PS\Core`}); err != nil {
			t.Fatal(err)
		}
	})
	if !strings.Contains(out, `Runtime\PS\Core\`) || strings.Contains(out, `Runtime\PS\Files`) {
		t.Errorf("a Runtime\\PS\\Core filter listed the wrong areas:\n%.300s", out)
	}

	set, run = newCommand()
	if err := set.Set("json", "true"); err != nil {
		t.Fatal(err)
	}
	out = captureStdout(t, func() {
		if err := run(context.Background(), nil); err != nil {
			t.Fatal(err)
		}
	})
	if !strings.Contains(out, `"layer": "ps"`) {
		t.Errorf("JSON misses the layer:\n%.300s", out)
	}

	set, run = newCommand()
	if err := set.Set("bindings", "true"); err != nil {
		t.Fatal(err)
	}
	if err := run(context.Background(), nil); err == nil {
		t.Error("--areas mixed with --bindings was accepted")
	}
}

// runOut runs the exported entry point with os.Stdout on a pipe and returns
// the output it wrote.
func runOut(t *testing.T, args []string, bindings, classes, api, asJSON bool) (string, error) {
	t.Helper()

	var runErr error
	out := captureStdout(t, func() {
		runErr = pkg.Run(args, bindings, classes, api, asJSON)
	})
	return out, runErr
}

func captureStdout(t *testing.T, fn func()) string {
	t.Helper()

	file, err := os.CreateTemp(t.TempDir(), "stdout")
	if err != nil {
		t.Fatal(err)
	}
	saved := os.Stdout
	os.Stdout = file
	fn()
	os.Stdout = saved
	file.Close()

	data, err := os.ReadFile(file.Name())
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}
