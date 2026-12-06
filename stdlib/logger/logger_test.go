package logger_test

import (
	"context"
	"errors"
	"log/slog"
	"strings"
	"testing"

	pkg "github.com/titpetric/phpscript/stdlib/logger"
	"github.com/titpetric/phpscript/telemetry"
)

// discard is a logger writing its lines nowhere, for a test that looks at the
// trace alone.
func discard(l *pkg.Logger) *pkg.Logger {
	return l.WithLogger(slog.New(slog.NewTextHandler(&strings.Builder{}, nil)))
}

// recordingTrace returns a recording trace and a context holding it.
func recordingTrace(t *testing.T) (context.Context, *telemetry.Trace) {
	t.Helper()

	traceOptions := telemetry.NewOptions("phpscript")
	// oida records only with Enabled set; a test that reads its traces back
	// sets it.
	traceOptions.Enabled = true
	tracer, err := telemetry.New(traceOptions)
	if err != nil {
		t.Fatal(err)
	}
	ctx, trace, err := tracer.StartTrace(context.Background(), "request")
	if err != nil {
		t.Fatal(err)
	}
	return ctx, trace
}

// TestLoggerTrace covers the logger's effect on the trace: Error fails the
// span the work runs in and leaves it open, Warn leaves it clean, and the trace
// records no other line.
func TestLoggerTrace(t *testing.T) {
	t.Run("error fails the span", func(t *testing.T) {
		t.Parallel()
		ctx, trace := recordingTrace(t)
		ctx, span := telemetry.Start(ctx, "migrate", telemetry.KindDatabase)
		log := discard(pkg.New(ctx, "migrate"))
		log.Info("migration", "file", "schema.up.sql", "status", "OK")
		log.Error("failed", "file", "broken.up.sql", "error", errors.New("syntax error"))
		span.End()

		spans := trace.Clone().Spans[1:]
		if len(spans) != 1 {
			t.Fatalf("spans = %+v", spans)
		}
		if spans[0].Name != "migrate" || len(spans[0].Attributes) != 0 {
			t.Fatalf("span = %+v", spans[0])
		}
		if spans[0].Err() == nil || !strings.Contains(spans[0].ErrorText, "failed: syntax error") {
			t.Fatalf("span error = %q", spans[0].ErrorText)
		}
	})

	t.Run("error without error value", func(t *testing.T) {
		t.Parallel()
		ctx, trace := recordingTrace(t)
		ctx, span := telemetry.Start(ctx, "migrate", telemetry.KindDatabase)
		discard(pkg.New(ctx, "migrate")).Error("failed", "file", "broken.up.sql")
		span.End()

		spans := trace.Clone().Spans[1:]
		if len(spans) != 1 || spans[0].ErrorText != "failed" {
			t.Fatalf("spans = %+v", spans)
		}
	})

	t.Run("leaves the span open", func(t *testing.T) {
		t.Parallel()
		ctx, trace := recordingTrace(t)
		ctx, span := telemetry.Start(ctx, "migrate", telemetry.KindDatabase)
		discard(pkg.New(ctx, "migrate")).Error("failed", "error", errors.New("syntax error"))

		// Read before the caller ends it: the span records the failure and is
		// still open.
		recorded := trace.Clone().Spans[1]
		if recorded.Err() == nil {
			t.Error("the span did not record the error the logger reported")
		}
		if recorded.Ended() {
			t.Fatal("Error ended the span, which belongs to whoever opened it")
		}

		span.End()
		if ended := trace.Clone().Spans[1]; !ended.Ended() || ended.Duration <= 0 {
			t.Errorf("after the caller ended it, span = %+v", ended)
		}
	})

	t.Run("warn leaves the span alone", func(t *testing.T) {
		t.Parallel()
		ctx, trace := recordingTrace(t)
		ctx, span := telemetry.Start(ctx, "session", telemetry.KindCache)
		discard(pkg.New(ctx, "session")).Warn("storage fell back to memory", "error", errors.New("read-only file system"))
		span.End()

		spans := trace.Clone().Spans[1:]
		if len(spans) != 1 {
			t.Fatalf("spans = %+v", spans)
		}
		if spans[0].Err() != nil || spans[0].ErrorText != "" {
			t.Errorf("span error = %q, want a span a warning did not fail", spans[0].ErrorText)
		}
	})

	t.Run("records nothing for info", func(t *testing.T) {
		t.Parallel()
		ctx, trace := recordingTrace(t)
		ctx, span := telemetry.Start(ctx, "migrate", telemetry.KindDatabase)
		log := discard(pkg.New(ctx, "migrate"))
		for _, file := range []string{"0001.up.sql", "0002.up.sql", "0003.up.sql"} {
			log.Info("migration", "file", file, "status", "OK")
		}
		span.End()

		// Three lines logged, one span recorded, no attributes and no error.
		spans := trace.Clone().Spans[1:]
		if len(spans) != 1 {
			t.Fatalf("spans = %+v, want the one the work opened", spans)
		}
		if spans[0].Err() != nil || len(spans[0].Attributes) != 0 {
			t.Errorf("span = %+v, want no error and no attributes", spans[0])
		}
	})
}

// TestLoggerLog covers the half of the logger that is a logger: the message
// and its values reach slog, defaulted to the process logger, and a nil logger
// writes nothing.
func TestLoggerLog(t *testing.T) {
	t.Run("writes to slog", func(t *testing.T) {
		t.Parallel()
		var logged strings.Builder
		log := pkg.New(context.Background(), "migrate").
			WithLogger(slog.New(slog.NewTextHandler(&logged, nil)))
		log.Info("migration", "file", "schema.up.sql")
		log.Warn("degraded", "file", "late.up.sql")
		log.Error("failed", "error", errors.New("syntax error"))

		lines := strings.Split(strings.TrimRight(logged.String(), "\n"), "\n")
		if len(lines) != 3 {
			t.Fatalf("logged = %q", logged.String())
		}
		if !strings.Contains(lines[0], `level=INFO msg="migrate migration" file=schema.up.sql`) {
			t.Errorf("info line = %q", lines[0])
		}
		if !strings.Contains(lines[1], `level=WARN msg="migrate degraded" file=late.up.sql`) {
			t.Errorf("warn line = %q", lines[1])
		}
		if !strings.Contains(lines[2], `level=ERROR msg="migrate failed" error="syntax error"`) {
			t.Errorf("error line = %q", lines[2])
		}
	})

	t.Run("names the message", func(t *testing.T) {
		t.Parallel()
		for _, test := range []struct {
			name string
			msg  string
			want string
		}{
			{name: "migrate", msg: "migration", want: "migrate migration"},
			{name: "", msg: "migration", want: "migration"},
			{name: "migrate", msg: "", want: "migrate"},
		} {
			var logged strings.Builder
			pkg.New(context.Background(), test.name).
				WithLogger(slog.New(slog.NewTextHandler(&logged, nil))).
				Info(test.msg)
			plain := strings.Contains(logged.String(), "msg="+test.want+"\n")
			quoted := strings.Contains(logged.String(), `msg="`+test.want+`"`)
			if !plain && !quoted {
				t.Errorf("label(%q, %q) logged %q, want the message %q", test.name, test.msg, logged.String(), test.want)
			}
		}
	})

	t.Run("without trace", func(t *testing.T) {
		t.Parallel()
		log := discard(pkg.New(context.Background(), "migrate"))
		log.Info("migration", "file", "schema.up.sql")
		log.Error("failed", "error", errors.New("syntax error"))

		var absent *pkg.Logger
		absent.Info("migration", "file", "schema.up.sql")
		absent.Error("failed", "error", errors.New("syntax error"))
		if absent.WithLogger(slog.Default()) != nil {
			t.Error("WithLogger on a nil logger returned a logger")
		}
	})
}

// TestLoggerDefaultsToSlogDefault covers a logger nobody configured, which
// writes where the process writes the rest of its log.
func TestLoggerDefaultsToSlogDefault(t *testing.T) {
	var logged strings.Builder
	previous := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(&logged, nil)))
	defer slog.SetDefault(previous)

	pkg.New(context.Background(), "migrate").Info("migration", "file", "schema.up.sql")

	if !strings.Contains(logged.String(), `msg="migrate migration"`) {
		t.Errorf("logged = %q", logged.String())
	}
}
