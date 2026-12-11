package ps_test

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/titpetric/phpscript/modelutil"
	pkg "github.com/titpetric/phpscript/stdlib/ps"
	"github.com/titpetric/phpscript/telemetry"
)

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

	row.(map[string]any)["columns"] = int64(6)
	if got := rows.([]map[string]any)[0]["columns"]; got != int64(6) {
		t.Fatalf("added column = %#v", got)
	}
}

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

func newRecordedTrace(t *testing.T) (context.Context, *telemetry.Trace) {
	t.Helper()

	options := telemetry.NewOptions("phpscript")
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
