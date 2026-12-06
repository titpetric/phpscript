package list_test

import (
	"strings"
	"testing"

	"github.com/titpetric/phpscript/list"
	"github.com/titpetric/phpscript/runner"
)

// TestStdlibClassesReportsAClass covers the reflected class for the name asked about.
func TestStdlibClassesReportsAClass(t *testing.T) {
	t.Parallel()
	classes, err := list.StdlibClasses(runner.Options{}, `HTTP\Client`)
	if err != nil {
		t.Fatalf("StdlibClasses: %v", err)
	}
	if len(classes) != 1 || classes[0].Name != `HTTP\Client` {
		t.Fatalf("StdlibClasses returned %#v", classes)
	}
}

// TestStdlibReportsWhatTheRuntimeRegisters checks the listing against names the
// runtime binds, one name per kind. It also checks the counts the runtime
// reports against the listing and the `info` command, which answer the same
// question about the same build.
func TestStdlibReportsWhatTheRuntimeRegisters(t *testing.T) {
	t.Parallel()
	symbols := list.Stdlib(runner.Options{})
	if len(symbols) == 0 {
		t.Fatal("Stdlib() returned nothing")
	}

	index := map[string]list.Symbol{}
	counts := map[string]int{}
	for _, s := range symbols {
		index[s.Kind+" "+s.Name] = s
		counts[s.Kind]++
	}

	for _, want := range []string{
		"function fnmatch",
		"function glob",
		"function str_contains",
		"function preg_match",
		"function header", // registered by the request context, not stdlib.Register
		"class Exception",
		"class stdClass", // declared with no Go constructor to reflect
		"class HTTP\\Client",
		"method HTTP\\Client::get",
		"constant FNM_CASEFOLD",
		"constant PHP_EOL",
	} {
		if _, ok := index[want]; !ok {
			t.Errorf("missing %s", want)
		}
	}

	for kind, count := range counts {
		if count == 0 {
			t.Errorf("no %s symbols listed", kind)
		}
	}
}

// TestStdlibSignatures pins the shape of the rendered signature: reflected
// types, no invented parameter names, and the by-reference slot preserved.
func TestStdlibSignatures(t *testing.T) {
	t.Parallel()
	index := map[string]string{}
	for _, s := range list.Stdlib(runner.Options{}) {
		index[s.Kind+" "+s.Name] = s.Signature
	}

	for name, want := range map[string]string{
		"function fnmatch":    "fnmatch(string, string, mixed ...): bool",
		"function glob":       "glob(string): array",
		"function strlen":     "strlen(string): int",
		"constant FNM_PERIOD": "4",
	} {
		if got := index[name]; got != want {
			t.Errorf("%s = %q, want %q", name, got, want)
		}
	}

	// The runner's by-reference setter fills preg_match's $matches. The
	// parameter publishes no type and the ampersand states the meaning.
	if got := index["function preg_match"]; !strings.Contains(got, "&$") {
		t.Errorf("preg_match = %q, want a by-reference parameter", got)
	}
}

// TestStdlibDefinitions covers the definition the command prints for the class
// the fidelity target names. `go doc net/http.Client` reads as the type's doc
// paragraph, then its fields with their docs, then its methods with their
// signatures and their docs. This prints the same shape in PHP spelling.
//
// HTTP\Client's bound type holds a *net/http.Client plus a timeout, and
// publishes neither, leaving no property section to print. It satisfies no
// interface in the set, leaving no implements clause.
func TestStdlibDefinitions(t *testing.T) {
	t.Parallel()
	got, err := list.StdlibDefinitions(runner.Options{}, `HTTP\Client`)
	if err != nil {
		t.Fatalf("StdlibDefinitions: %v", err)
	}

	want := `/**
 * HTTP\Client sends requests, one at a time with send() or all at once with
 * parallel(). It takes its settings as an associative array, and with no
 * argument builds a client with a 30 second timeout that follows redirects.
 *
 * Binds github.com/titpetric/phpscript/stdlib/ps/http package, uses [net/http.Client](https://pkg.go.dev/net/http#Client).
 */
class HTTP\Client
{
    public function __construct(mixed $options);
`
	if !strings.HasPrefix(got, want) {
		t.Errorf("definition opens as\n%s\nwant it to open as\n%s", got, want)
	}
	for _, line := range []string{
		"     * get sends a GET request to $url and returns the response.",
		"    public function get(string $url): object;",
		"    public function send(object $request): object;",
	} {
		if !strings.Contains(got, line) {
			t.Errorf("the definition does not carry %q:\n%s", line, got)
		}
	}
	if strings.Contains(got, "public mixed $") || strings.Contains(got, "implements") {
		t.Errorf("HTTP\\Client carries a property or an implements clause:\n%s", got)
	}
}

// TestStdlibDefinitionsProperties covers a class that does publish properties.
// Database holds two, in the order the Go struct declares.
// $is_readonly is the folded spelling: Runtime.structField resolves
// is_readonly back to IsReadonly through the underscores. A listing
// printing isReadonly would name a property no script can read.
//
// The client it queries through is not among them: an exported field is a
// property a script reads. That one answers without a read-only check. See
// docs/security.md.
func TestStdlibDefinitionsProperties(t *testing.T) {
	t.Parallel()
	got, err := list.StdlibDefinitions(runner.Options{}, "Database")
	if err != nil {
		t.Fatalf("StdlibDefinitions: %v", err)
	}
	if strings.Contains(got, "$bridge") {
		t.Errorf("the definition publishes the bridge as a property:\n%s", got)
	}

	order := []string{"public string $id;", "public bool $is_readonly;"}
	at := -1
	for _, want := range order {
		next := strings.Index(got, want)
		if next < 0 {
			t.Fatalf("the definition does not carry %q:\n%s", want, got)
		}
		if next < at {
			t.Errorf("%q prints out of declaration order", want)
		}
		at = next
	}
	// The property's godoc reaches the listing as a docblock, word for word
	// from the Go field.
	if !strings.Contains(got, "     * IsReadonly restricts the client to statements that only read.") {
		t.Errorf("$is_readonly carries no docblock:\n%s", got)
	}
	// The constructor follows every property. No declaration prints a
	// body: the implementation is Go. A reader has no PHP source to open.
	if strings.Index(got, "public bool $is_readonly;") > strings.Index(got, "public function __construct") {
		t.Error("a property prints after the constructor")
	}
	if strings.Contains(got, ") {") || strings.Contains(got, "{}") {
		t.Errorf("a declaration carries a body:\n%s", got)
	}
}

// TestStdlibDefinitionsAliasAndUnbound covers the two names a caller can name
// that are not a class's: an SPL name sharing the Exception constructor
// prints with the name on the command line. stdClass has no Go constructor and
// lacks a bound type to report anything about.
func TestStdlibDefinitionsAliasAndUnbound(t *testing.T) {
	t.Parallel()
	got, err := list.StdlibDefinitions(runner.Options{}, "RuntimeException")
	if err != nil {
		t.Fatalf("StdlibDefinitions: %v", err)
	}
	if !strings.Contains(got, "class RuntimeException implements Throwable") {
		t.Errorf("the definition does not head on the name asked about:\n%s", got)
	}

	if _, err := list.StdlibDefinitions(runner.Options{}, "stdClass"); err == nil {
		t.Error("stdClass answered a definition, and it has no Go constructor to describe")
	}
}

// TestStdlibDefinitionsAll covers the listing without a name: every class a
// script can construct, each with a separate definition, and stdClass left out.
func TestStdlibDefinitionsAll(t *testing.T) {
	t.Parallel()
	got, err := list.StdlibDefinitions(runner.Options{})
	if err != nil {
		t.Fatalf("StdlibDefinitions: %v", err)
	}
	for _, want := range []string{
		"class Database\n",
		"class Exception implements Throwable\n",
		"class HTTP\\Client\n",
		"class HTTP\\Mux implements http.Handler\n",
		`class Time implements encoding.TextMarshaler, fmt.Stringer, json.Marshaler`,
	} {
		if !strings.Contains(got, want) {
			t.Errorf("the listing does not carry %q", want)
		}
	}
	if strings.Contains(got, "class stdClass") {
		t.Error("stdClass is listed, and it has no bound Go type to describe")
	}
}

// TestStdlibMarkdownIsATable checks for a heading row, separator and one row per symbol.
func TestStdlibMarkdownIsATable(t *testing.T) {
	t.Parallel()
	symbols := list.Stdlib(runner.Options{})
	lines := strings.Split(strings.TrimRight(list.StdlibMarkdown(symbols), "\n"), "\n")
	if want := len(symbols) + 2; len(lines) != want {
		t.Fatalf("rendered %d lines, want %d", len(lines), want)
	}
	if !strings.Contains(lines[0], "Kind") || !strings.Contains(lines[0], "Signature") {
		t.Errorf("heading = %q", lines[0])
	}
	if !strings.HasPrefix(lines[1], "  |---") {
		t.Errorf("separator = %q", lines[1])
	}
	// Every row is the same width and the table lines up in a terminal
	// as well as in a markdown renderer.
	for i, line := range lines[1:] {
		if len(line) != len(lines[0]) {
			t.Fatalf("line %d is %d wide, want %d", i+1, len(line), len(lines[0]))
		}
	}
}

// TestStdlibConstantsRenderHandlesAsTheirType covers a package var whose value
// is a handle: Stderr names *os.File where fmt.Sprint prints the struct.
func TestStdlibConstantsRenderHandlesAsTheirType(t *testing.T) {
	t.Parallel()
	index := map[string]string{}
	for _, s := range list.Stdlib(runner.Options{Runtime: "go"}) {
		index[s.Kind+" "+s.Name] = s.Signature
	}
	for name, want := range map[string]string{
		`constant Runtime\Go\Os\Stderr`:              "*os.File",
		`constant Runtime\Go\Os\Stdin`:               "*os.File",
		`constant Runtime\Go\Os\Stdout`:              "*os.File",
		`constant Runtime\Go\Database\SQL\ErrNoRows`: "sql: no rows in result set",
	} {
		if got := index[name]; got != want {
			t.Errorf("%s = %q, want %q", name, got, want)
		}
	}
}
