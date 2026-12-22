package ps_test

import (
	"reflect"
	"strings"
	"testing"

	"github.com/titpetric/phpscript/model"
)

func TestParseURL(t *testing.T) {
	t.Parallel()
	got := callPHP(t, "parse_url", "http://user:pass@host:8080/path?q=1#frag")
	parsed, ok := got.(*model.Array)
	if !ok {
		t.Fatalf("parse_url returned %T, want *model.Array", got)
	}
	wantKeys := []any{"scheme", "host", "port", "user", "pass", "path", "query", "fragment"}
	if !reflect.DeepEqual(parsed.Keys(), wantKeys) {
		t.Errorf("keys = %v, want %v", parsed.Keys(), wantKeys)
	}
	for key, want := range map[string]any{
		"scheme":   "http",
		"host":     "host",
		"port":     int64(8080),
		"user":     "user",
		"pass":     "pass",
		"path":     "/path",
		"query":    "q=1",
		"fragment": "frag",
	} {
		if value, _ := parsed.Get(key); value != want {
			t.Errorf("%s = %#v, want %#v", key, value, want)
		}
	}
}

func TestParseURLEdgeCases(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		url  string
		key  int64
		want any
	}{
		{url: "HTTP://EXAMPLE.COM/Path", key: 0, want: "HTTP"},
		{url: "HTTP://EXAMPLE.COM/Path", key: 1, want: "EXAMPLE.COM"},
		{url: "//example.com/path", key: 1, want: "example.com"},
		{url: "//example.com/path", key: 5, want: "/path"},
		{url: "path", key: 5, want: "path"},
		{url: "?q=1", key: 6, want: "q=1"},
		{url: "#frag", key: 7, want: "frag"},
		{url: "http://host:0", key: 2, want: int64(0)},
		{url: "http://host:", key: 1, want: "host"},
		{url: "http://[::1]:8080/a", key: 1, want: "[::1]"},
		{url: "host:8080/path", key: 1, want: "host"},
		{url: "http:///path", key: 0, want: false},
		{url: "http://host:65536", key: 0, want: false},
		{url: "", key: 5, want: ""},
		{url: "http://host", key: 7, want: nil},
	} {
		got := callPHP(t, "parse_url", tc.url, tc.key)
		if !reflect.DeepEqual(got, tc.want) {
			t.Errorf("parse_url(%q, %d) = %#v, want %#v", tc.url, tc.key, got, tc.want)
		}
	}
}

func TestParseURLComponentError(t *testing.T) {
	t.Parallel()
	got := runPHP(t, `<?php
try {
	var_dump(parse_url("http://host", 8));
} catch (ValueError $e) {
	echo $e->getMessage();
}`)
	if !strings.Contains(got, "parse_url(): Argument #2 ($component) must be a valid URL component identifier, 8 given") {
		t.Errorf("invalid component reported %q", got)
	}
}
