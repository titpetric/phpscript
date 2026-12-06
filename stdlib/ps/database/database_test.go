package database_test

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/titpetric/phpscript/modelutil"
	pkg "github.com/titpetric/phpscript/stdlib/ps/database"
	"github.com/titpetric/phpscript/telemetry"
)

// The CRUD helpers write by definition. A read-only client refuses them before
// it builds a statement. The nil Bridge asserts that no statement reached the
// database: running a helper would panic.
func TestDatabaseReadonlyRefusesWrites(t *testing.T) {
	t.Parallel()
	database := &pkg.Database{IsReadonly: true}
	ctx := context.Background()

	for _, test := range []struct {
		name string
		call func() (any, error)
		want string
	}{
		{name: "insert", want: "insert", call: func() (any, error) {
			return database.Insert(ctx, "users", map[string]any{"name": "Ada"})
		}},
		{name: "replace", want: "replace", call: func() (any, error) {
			return database.Replace(ctx, "users", map[string]any{"name": "Ada"})
		}},
		{name: "update", want: "update", call: func() (any, error) {
			return database.Update(ctx, "users", map[string]any{"name": "Ada"}, "id")
		}},
	} {
		t.Run(test.name, func(t *testing.T) {
			value, err := test.call()
			if !errors.Is(err, pkg.ErrReadOnly) || !strings.Contains(err.Error(), test.want+" is not allowed") {
				t.Fatalf("err = %v", err)
			}
			if value != nil {
				t.Fatalf("value = %#v, want nil", value)
			}
		})
	}
}

// Statements reach the database as text. The boundary reads the text. The
// leading keyword decides; a tag in front does not.
func TestDatabaseReadonlyRefusesWritingStatements(t *testing.T) {
	t.Parallel()
	database := newLiveDatabase(t)
	ctx := context.Background()

	statements := []struct {
		query   string
		refused bool
	}{
		{query: "select id from users"},
		{query: "/* userGet */ SELECT * FROM user"},
		{query: "  \n show tables"},
		{query: "describe users"},
		{query: "insert into users (name) values ('Ada')", refused: true},
		{query: "/* userSave */ UPDATE user SET name = 'Ada'", refused: true},
		{query: "delete from users", refused: true},
		{query: "create table t (id integer)", refused: true},
		{query: "alter table users add column notes text", refused: true},
		{query: "-- just a comment", refused: true},
		{query: "", refused: true},
	}

	database.IsReadonly = true
	for _, test := range statements {
		t.Run(test.query, func(t *testing.T) {
			_, err := database.Query(ctx, test.query)
			if refused := errors.Is(err, pkg.ErrReadOnly); refused != test.refused {
				t.Fatalf("refused = %t, err = %v", refused, err)
			}
		})
	}

	// The same statement on an unrestricted client is never refused. A
	// comment-only statement and an empty one cannot run, so only the read-only
	// side classifies them.
	database.IsReadonly = false
	for _, test := range statements {
		if test.query == "" || strings.HasPrefix(strings.TrimSpace(test.query), "--") {
			continue
		}
		t.Run("writable/"+test.query, func(t *testing.T) {
			if _, err := database.Query(ctx, test.query); errors.Is(err, pkg.ErrReadOnly) {
				t.Fatalf("writable client refused %q: %v", test.query, err)
			}
		})
	}
}

// A refused statement never reaches the query log and the span measuring the
// call records the refusal. Otherwise a wrong refusal leaves nothing behind
// to debug it with.
func TestDatabaseReadonlyRecordsRefusalOnSpan(t *testing.T) {
	t.Parallel()
	ctx, trace := newRecordedTrace(t)

	database := &pkg.Database{ID: "db", IsReadonly: true}
	if _, err := database.Query(ctx, "/* purge */ DELETE FROM user"); !errors.Is(err, pkg.ErrReadOnly) {
		t.Fatalf("err = %v", err)
	}

	spans := trace.Clone().Spans
	span := spans[len(spans)-1]
	if span.Name != "db.Query" || span.Err() == nil || !strings.Contains(span.ErrorText, "delete is not allowed") {
		t.Fatalf("span = %+v", span)
	}
	if span.Attributes["query_type"] != "delete" || span.Attributes["query_comment"] != "purge" {
		t.Fatalf("attributes = %+v", span.Attributes)
	}
}

// TestDatabaseRowsAreReadableAsPHPArrays pins the row representation Get and
// GetAll hand to the VM: the bridge's own []map[string]any, uncopied. The VM's
// value-model helpers must see it as an array-like value with the columns
// reachable by key, as foreach and $row["col"] both read it.
func TestDatabaseRowsAreReadableAsPHPArrays(t *testing.T) {
	t.Parallel()
	rows := any([]map[string]any{{
		"id":   int64(1),
		"name": "catalogue",
	}})

	if !modelutil.IsCollection(rows) {
		t.Fatalf("rows are not array-like: %#v", rows)
	}
	if n, _ := modelutil.LenValues(rows); n != 1 {
		t.Fatalf("rows length = %d", n)
	}

	var row any
	modelutil.RangeValues(rows, func(key, value any) bool {
		if key != int64(0) {
			t.Fatalf("row key = %#v", key)
		}
		row = value
		return false
	})

	columns := map[string]any{}
	modelutil.RangeValues(row, func(key, value any) bool {
		columns[key.(string)] = value
		return true
	})
	if columns["name"] != "catalogue" || columns["id"] != int64(1) {
		t.Fatalf("columns = %#v", columns)
	}

	// A row is a Go map. A script adding a column mutates the row the result
	// set holds, the same reference semantics the *model.Array copy had.
	row.(map[string]any)["columns"] = int64(6)
	if got := rows.([]map[string]any)[0]["columns"]; got != int64(6) {
		t.Fatalf("added column = %#v", got)
	}
}

// TestDatabase_SetID covers the name a constructed client records. The
// runtime passes the receiving PHP variable. Every span the client opens names
// it. Each trace then tells two clients in one request apart.
func TestDatabase_SetID(t *testing.T) {
	t.Parallel()
	database := newLiveDatabase(t)

	database.SetID("catalogue")
	if database.ID != "catalogue" {
		t.Errorf("ID = %q, want %q", database.ID, "catalogue")
	}

	ctx, trace := newRecordedTrace(t)
	if _, err := database.Get(ctx, "select name from users where id = ?", 1); err != nil {
		t.Fatalf("Get: %v", err)
	}
	span := spanNamed(t, trace, "catalogue.Get")
	if span.Name != "catalogue.Get" {
		t.Errorf("span = %q, want the client-qualified name", span.Name)
	}
}

// TestDatabase_Connect covers pinning the client to one connection out of the
// pool. A temporary table and session variable both belong to a connection.
// A script that creates one reserves the connection first; the reads that
// follow use the reserved connection.
func TestDatabase_Connect(t *testing.T) {
	t.Parallel()
	database := newLiveDatabase(t)

	if _, err := database.Connect(t.Context()); err != nil {
		t.Fatalf("Connect: %v", err)
	}
	value, err := database.Get(t.Context(), "select name from users where id = 1")
	if err != nil {
		t.Fatalf("Get on the reserved connection: %v", err)
	}
	if row := value.(map[string]any); row["name"] != "Ada" {
		t.Fatalf("the reserved connection read %#v", row)
	}
}

// TestDatabase_Close covers releasing the reserved connection. The pool holds
// one connection. A read after Close is the evidence it went back: a
// reservation left open would block until the context expired.
func TestDatabase_Close(t *testing.T) {
	t.Parallel()
	database := newLiveDatabase(t)

	if _, err := database.Connect(t.Context()); err != nil {
		t.Fatalf("Connect: %v", err)
	}
	if _, err := database.Close(t.Context()); err != nil {
		t.Fatalf("Close: %v", err)
	}
	if _, err := database.Get(t.Context(), "select name from users where id = 1"); err != nil {
		t.Fatalf("Get after Close: %v", err)
	}
}

// TestDatabase_Begin covers the span a transaction opens. It stays open until
// Commit or Rollback ends the span. The transaction then reads as a single
// region on the trace, and needs no pair of markers for a reader to match up.
func TestDatabase_Begin(t *testing.T) {
	t.Parallel()
	ctx, trace := newRecordedTrace(t)
	database := newLiveDatabase(t)
	database.SetID("db")

	if _, err := database.Begin(ctx); err != nil {
		t.Fatalf("Begin: %v", err)
	}
	t.Cleanup(func() { _, _ = database.Rollback(context.Background()) })

	spans := trace.Clone().Spans
	span := spans[len(spans)-1]
	if span.Name != "db.Begin" {
		t.Fatalf("span = %q, want the transaction span", span.Name)
	}
	if span.Ended() {
		t.Error("the transaction span closed at Begin, want it open until the outcome")
	}
}

// TestDatabase_Commit covers the committed outcome: the row survives the
// transaction, and Commit renames the span Begin opened for the outcome and
// ends it. This span measures the whole transaction.
func TestDatabase_Commit(t *testing.T) {
	t.Parallel()
	ctx, trace := newRecordedTrace(t)
	database := newLiveDatabase(t)
	database.SetID("db")

	if _, err := database.Begin(ctx); err != nil {
		t.Fatalf("Begin: %v", err)
	}
	if _, err := database.Insert(ctx, "users", map[string]any{"id": 3, "name": "Katherine"}); err != nil {
		t.Fatalf("Insert: %v", err)
	}
	if _, err := database.Commit(ctx); err != nil {
		t.Fatalf("Commit: %v", err)
	}

	if span := spanNamed(t, trace, "db.Commit"); !span.Ended() {
		t.Errorf("transaction span = %+v, want it ended", span)
	}

	value, err := database.Get(ctx, "select name from users where id = 3")
	if err != nil {
		t.Fatalf("Get after Commit: %v", err)
	}
	if row := value.(map[string]any); row["name"] != "Katherine" {
		t.Fatalf("the committed row reads back as %#v", row)
	}
}

// TestDatabase_Rollback covers the discarded outcome: the row never lands, and
// the span Begin opened takes the rollback as its name. A trace then says which
// way a transaction ended without another span to pair with it.
func TestDatabase_Rollback(t *testing.T) {
	t.Parallel()
	ctx, trace := newRecordedTrace(t)
	database := newLiveDatabase(t)
	database.SetID("db")

	if _, err := database.Begin(ctx); err != nil {
		t.Fatalf("Begin: %v", err)
	}
	if _, err := database.Insert(ctx, "users", map[string]any{"id": 4, "name": "Hedy"}); err != nil {
		t.Fatalf("Insert: %v", err)
	}
	if _, err := database.Rollback(ctx); err != nil {
		t.Fatalf("Rollback: %v", err)
	}

	if span := spanNamed(t, trace, "db.Rollback"); !span.Ended() {
		t.Errorf("transaction span = %+v, want it ended", span)
	}

	missing, err := database.Get(ctx, "select name from users where id = 4")
	if err != nil {
		t.Fatalf("Get after Rollback: %v", err)
	}
	if missing != false {
		t.Errorf("the rolled back row reads back as %#v, want false", missing)
	}
}

// TestDatabase_InsertID covers the key the server generated for the last
// insert. That key is the only part of an INSERT the statement does not name.
// A script writing a row with an autoincrement key reads the new id here.
func TestDatabase_InsertID(t *testing.T) {
	t.Parallel()
	database := newLiveDatabase(t)

	if _, err := database.Insert(t.Context(), "users", map[string]any{"name": "Katherine"}); err != nil {
		t.Fatalf("Insert: %v", err)
	}
	id, err := database.InsertID(t.Context())
	if err != nil {
		t.Fatalf("InsertID: %v", err)
	}
	if id != int64(3) {
		t.Errorf("InsertID() = %#v, want 3 after the two seeded rows", id)
	}
}

// TestDatabase_RowsAffected covers the count of the last write. An UPDATE
// names a condition and reports how many rows matched. A script learns
// whether the write landed from this count alone.
func TestDatabase_RowsAffected(t *testing.T) {
	t.Parallel()
	database := newLiveDatabase(t)

	if _, err := database.Query(t.Context(), "update users set name = 'Grace Hopper' where id = 2"); err != nil {
		t.Fatalf("Query: %v", err)
	}
	rows, err := database.RowsAffected(t.Context())
	if err != nil {
		t.Fatalf("RowsAffected: %v", err)
	}
	if rows != int64(1) {
		t.Errorf("RowsAffected() = %#v, want 1", rows)
	}
}

// newRecordedTrace returns a context holding a recording trace and the trace
// value. A test reads back the spans a call left in the trace.
func newRecordedTrace(t *testing.T) (context.Context, *telemetry.Trace) {
	t.Helper()

	options := telemetry.NewOptions("phpscript")
	// oida records only when the options enable it. Tests that read traces
	// back enable it.
	options.Enabled = true
	tracer, err := telemetry.New(options)
	if err != nil {
		t.Fatal(err)
	}
	ctx, trace, err := tracer.StartTrace(context.Background(), "request")
	if err != nil {
		t.Fatal(err)
	}
	return ctx, trace
}

// spanNamed returns the span with the given name from a trace. The spans
// arrive in the order they opened. A transaction span opens first and ends
// last. The last span recorded is seldom the span under test.
func spanNamed(t *testing.T, trace *telemetry.Trace, name string) *telemetry.Span {
	t.Helper()

	spans := trace.Clone().Spans
	for _, span := range spans {
		if span.Name == name {
			return span
		}
	}
	t.Fatalf("no span named %q among %+v", name, spans)
	return nil
}
