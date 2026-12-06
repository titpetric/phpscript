package runner_test

import (
	"strings"
	"testing"

	rt "github.com/titpetric/phpscript/runner"
)

// TestRegisterClassSource covers a host contributing a source file whose
// declarations become classes in the runtime.
func TestRegisterClassSource(t *testing.T) {
	t.Parallel()
	var out strings.Builder
	r := mustNew(t, &out, rt.Options{})
	r.RegisterClassSource("host:shapes.php", `<?php
interface Shape { public function area(): int; }
class Square implements Shape { private $s; public function __construct($s) { $this->s = $s; } public function area(): int { return $this->s * $this->s; } }
class Circle { public function name(): string { return "circle"; } }
`, "Square", "Circle", "Shape")

	program, err := r.Load(`<?php
$s = new Square(3);
echo $s->area(), (new Circle)->name(), new Square(2) instanceof Shape ? "Y" : "N";
`)
	if err != nil {
		t.Fatal(err)
	}
	if err := r.Run(program); err != nil {
		t.Fatal(err)
	}
	if want := "9circleY"; out.String() != want {
		t.Fatalf("got %q, want %q", out.String(), want)
	}
}
