package ps_test

import (
	"testing"
)

func TestDatabase_Get(t *testing.T) {
	t.Parallel()
	database := newLiveDatabase(t)

	value, err := database.Get(t.Context(), "select name from users where id = ?", 1)
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	row, ok := value.(map[string]any)
	if !ok || row["name"] != "Ada" {
		t.Fatalf("Get returned %#v, want a row holding Ada", value)
	}

	missing, err := database.Get(t.Context(), "select name from users where id = ?", 99)
	if err != nil {
		t.Fatalf("Get over no rows: %v", err)
	}
	if missing != false {
		t.Errorf("Get over no rows = %#v, want false", missing)
	}
}

func TestDatabase_GetAll(t *testing.T) {
	t.Parallel()
	database := newLiveDatabase(t)

	value, err := database.GetAll(t.Context(), "select name from users order by id")
	if err != nil {
		t.Fatalf("GetAll: %v", err)
	}
	rows, ok := value.([]map[string]any)
	if !ok {
		t.Fatalf("GetAll returned %T, want a slice of rows", value)
	}
	if len(rows) != 2 || rows[0]["name"] != "Ada" || rows[1]["name"] != "Grace" {
		t.Fatalf("rows = %#v, want Ada then Grace", rows)
	}
}
