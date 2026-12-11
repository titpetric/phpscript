package telemetry_test

import (
	"context"
	"testing"

	pkg "github.com/titpetric/phpscript/telemetry"
)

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

	pkg.StartSpan(ctx, "flush", pkg.KindInternal).End()
	spans = trace.Clone().Spans
	if last := spans[len(spans)-1]; last.Filename != "" || last.Line != 0 {
		t.Errorf("span source = %q:%d, want nothing recorded", last.Filename, last.Line)
	}
}
