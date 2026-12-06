package telemetry_test

import (
	"context"
	"testing"

	pkg "github.com/titpetric/phpscript/telemetry"
)

// TestSourceValue covers the values a foreign context value returns for the
// two span-source keys: the values the WithSpan wrappers attach, plus a false
// for an empty location. The caller falls down its parent chain the way an
// unwrapped context does.
func TestSourceValue(t *testing.T) {
	t.Parallel()
	carrier := pkg.WithSpanLine(pkg.WithSpanFilename(context.Background(), "x"), 1)
	ctx := carrierThrough{Context: context.Background(), filename: "public/index.php", line: 23}
	if filename, line := pkg.SpanSource(ctx); filename != "public/index.php" || line != 23 {
		t.Errorf("SpanSource() = %q, %d, want the carried fields", filename, line)
	}
	empty := carrierThrough{Context: carrier}
	if filename, line := pkg.SpanSource(empty); filename != "x" || line != 1 {
		t.Errorf("SpanSource() = %q, %d, want the parent's values when the fields are empty", filename, line)
	}
}

// carrierThrough is the shape runner.bindingCtx has: the location as fields,
// answered through SourceValue, with the parent for everything else.
type carrierThrough struct {
	context.Context
	filename string
	line     int
}

func (c carrierThrough) Value(key any) any {
	if v, ok := pkg.SourceValue(key, c.filename, c.line); ok {
		return v
	}
	return c.Context.Value(key)
}

// TestSpanSource covers the source location a span records. PHP has no lexical
// scope a Go caller can read; the interpreter publishes the file and line of
// the statement it runs into the context a binding runs in. The write drops
// an empty filename or a line at zero or below. No span records a
// location of "" or 0 as if a PHP frame published it.
func TestSpanSource(t *testing.T) {
	t.Parallel()
	for _, test := range []struct {
		name     string
		ctx      context.Context
		filename string
		line     int
	}{
		{
			name: "no PHP frame published one",
			ctx:  context.Background(),
		},
		{
			name:     "file and line",
			ctx:      pkg.WithSpanLine(pkg.WithSpanFilename(context.Background(), "public/index.php"), 23),
			filename: "public/index.php",
			line:     23,
		},
		{
			name: "an empty filename is dropped",
			ctx:  pkg.WithSpanFilename(context.Background(), ""),
		},
		{
			name: "a zero line is dropped",
			ctx:  pkg.WithSpanLine(context.Background(), 0),
		},
		{
			name: "a negative line is dropped",
			ctx:  pkg.WithSpanLine(context.Background(), -1),
		},
		{
			name:     "the innermost frame answers",
			ctx:      pkg.WithSpanLine(pkg.WithSpanLine(pkg.WithSpanFilename(context.Background(), "queries/users.php"), 1), 9),
			filename: "queries/users.php",
			line:     9,
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			filename, line := pkg.SpanSource(test.ctx)
			if filename != test.filename || line != test.line {
				t.Errorf("SpanSource() = %q, %d, want %q, %d", filename, line, test.filename, test.line)
			}
		})
	}
}

// TestWithSpanFilename covers the location reaching a span. A binding
// instruments without naming a file; every span started from that context
// records the file and line number the interpreter published.
func TestWithSpanFilename(t *testing.T) {
	t.Parallel()
	tracer := newRecordingTracer(t)
	ctx, trace, err := tracer.StartTrace(context.Background(), "GET /users.php")
	if err != nil {
		t.Fatal(err)
	}

	pkg.StartSpan(pkg.WithSpanLine(pkg.WithSpanFilename(ctx, "queries/users.php"), 23), "SELECT users", pkg.KindDatabase).End()

	spans := trace.Clone().Spans
	span := spans[len(spans)-1]
	if span.Filename != "queries/users.php" || span.Line != 23 {
		t.Errorf("span source = %q:%d, want queries/users.php:23", span.Filename, span.Line)
	}

	// A span started without a location records none and a Go-only call does
	// not inherit the line of whatever ran before it.
	pkg.StartSpan(ctx, "flush", pkg.KindInternal).End()
	spans = trace.Clone().Spans
	if last := spans[len(spans)-1]; last.Filename != "" || last.Line != 0 {
		t.Errorf("span source = %q:%d, want nothing recorded", last.Filename, last.Line)
	}
}
