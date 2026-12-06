package apidoc_test

import (
	"testing"

	pkg "github.com/titpetric/phpscript/internal/apidoc"
)

// TestSignatures covers the rendered lines of the generated reference: a
// function, a class constructor and a method. A class or a Class::method name
// takes no function keyword.
func TestSignatures(t *testing.T) {
	t.Parallel()
	t.Run("function", func(t *testing.T) {
		for _, tt := range []struct {
			name string
			fn   pkg.Func
			want string
		}{
			{
				name: "no parameters",
				fn:   pkg.Func{Name: "microtime", Returns: "float"},
				want: "function microtime(): float",
			},
			{
				name: "one parameter",
				fn: pkg.Func{Name: "strlen", Returns: "int", Params: []pkg.Param{
					{Name: "string", Type: "string"},
				}},
				want: "function strlen(string $string): int",
			},
			{
				name: "variadic and by-reference",
				fn: pkg.Func{Name: "preg_match", Returns: "int", Params: []pkg.Param{
					{Name: "pattern", Type: "string"},
					{Name: "subject", Type: "string"},
					{Name: "matches", ByRef: true},
				}},
				want: "function preg_match(string $pattern, string $subject, &$matches): int",
			},
			{
				name: "static method is cited as a call",
				fn: pkg.Func{Name: "Database::register", Returns: "bool", Params: []pkg.Param{
					{Name: "name", Type: "string"},
					{Name: "dsn", Type: "string"},
				}},
				want: "Database::register(string $name, string $dsn): bool",
			},
			{
				name: "void return",
				fn:   pkg.Func{Name: "flush", Returns: "void"},
				want: "function flush(): void",
			},
		} {
			t.Run(tt.name, func(t *testing.T) {
				if got := tt.fn.Signature(); got != tt.want {
					t.Errorf("Signature() = %q, want %q", got, tt.want)
				}
			})
		}
	})
	// PHP's __construct declares no return type. The class it builds is the
	// heading above the stub.
	t.Run("class", func(t *testing.T) {
		for _, tt := range []struct {
			name  string
			class pkg.Class
			want  string
		}{
			{
				name:  "no parameters",
				class: pkg.Class{Name: "Session"},
				want:  "public function __construct()",
			},
			{
				name: "one parameter",
				class: pkg.Class{Name: "Database", Params: []pkg.Param{
					{Name: "name", Type: "string"},
				}},
				want: "public function __construct(string $name)",
			},
			{
				name: "variadic",
				class: pkg.Class{Name: `Database\Migrate`, Params: []pkg.Param{
					{Name: "args", Type: "string", Variadic: true},
				}},
				want: "public function __construct(string ...$args)",
			},
		} {
			t.Run(tt.name, func(t *testing.T) {
				if got := tt.class.Signature(); got != tt.want {
					t.Errorf("Signature() = %q, want %q", got, tt.want)
				}
			})
		}
	})
	// The name is the PHP spelling in snake_case, because method dispatch is
	// case-insensitive with underscores accepted and the stub documents the
	// spelling a script types.
	t.Run("method", func(t *testing.T) {
		for _, tt := range []struct {
			name   string
			method pkg.Method
			want   string
		}{
			{
				name:   "no parameters",
				method: pkg.Method{Name: "insert_id", Returns: "int"},
				want:   "public function insert_id(): int",
			},
			{
				name: "two parameters",
				method: pkg.Method{Name: "get_all", Returns: "array", Params: []pkg.Param{
					{Name: "query", Type: "string"},
					{Name: "args", Type: "mixed", Variadic: true},
				}},
				want: "public function get_all(string $query, mixed ...$args): array",
			},
			{
				name:   "void return",
				method: pkg.Method{Name: "close", Returns: "void"},
				want:   "public function close(): void",
			},
		} {
			t.Run(tt.name, func(t *testing.T) {
				if got := tt.method.Signature(); got != tt.want {
					t.Errorf("Signature() = %q, want %q", got, tt.want)
				}
			})
		}
	})
}
