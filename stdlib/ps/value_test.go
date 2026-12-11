package ps_test

import (
	"context"
	nethttp "net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/titpetric/phpscript/model"
	pkg "github.com/titpetric/phpscript/stdlib/ps"
)

func TestClientHeaders(t *testing.T) {
	t.Parallel()
	var gotNumber, gotName string
	server := httptest.NewServer(nethttp.HandlerFunc(func(w nethttp.ResponseWriter, r *nethttp.Request) {
		gotNumber = r.Header.Get("X-Number")
		gotName = r.Header.Get("X-Name")
	}))
	t.Cleanup(server.Close)

	client, err := pkg.NewClient(context.Background(), map[string]any{
		"headers": map[string]any{"X-Number": int64(42), "X-Name": "ada"},
	})
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	if _, err := client.Get(context.Background(), server.URL); err != nil {
		t.Fatalf("Get: %v", err)
	}
	if got, want := gotNumber+"|"+gotName, "42|ada"; got != want {
		t.Errorf("headers = %q, want %q", got, want)
	}
}

func TestClientFollowRedirects(t *testing.T) {
	t.Parallel()
	server := httptest.NewServer(nethttp.HandlerFunc(func(w nethttp.ResponseWriter, r *nethttp.Request) {
		if r.URL.Path == "/start" {
			w.Header().Set("Location", "/target")
			w.WriteHeader(nethttp.StatusFound)
			return
		}
		w.Write([]byte("target"))
	}))
	t.Cleanup(server.Close)

	for _, test := range []struct {
		name    string
		options map[string]any
		status  int64
	}{
		{name: "the default follows", status: int64(nethttp.StatusOK)},
		{name: "a string refuses", options: map[string]any{"follow_redirects": "off"}, status: int64(nethttp.StatusFound)},
		{name: "a bool refuses", options: map[string]any{"follow_redirects": false}, status: int64(nethttp.StatusFound)},
	} {
		t.Run(test.name, func(t *testing.T) {
			client, err := pkg.NewClient(context.Background(), test.options)
			if err != nil {
				t.Fatalf("NewClient: %v", err)
			}
			response, err := client.Get(context.Background(), server.URL+"/start")
			if err != nil {
				t.Fatalf("Get: %v", err)
			}
			if got := response.Status(); got != test.status {
				t.Errorf("status = %d, want %d", got, test.status)
			}
		})
	}
}

func TestClientOptionErrors(t *testing.T) {
	t.Parallel()
	options := model.NewArray()
	options.Set(int64(5), "x")

	for _, test := range []struct {
		name    string
		options any
		want    string
	}{
		{name: "headers must be a collection", options: map[string]any{"headers": "nope"}, want: "headers must be an array"},
		{name: "an unknown key is named", options: options, want: `unknown option "5"`},
	} {
		t.Run(test.name, func(t *testing.T) {
			if _, err := pkg.NewClient(context.Background(), test.options); err == nil || !strings.Contains(err.Error(), test.want) {
				t.Errorf("err = %v, want it to name %q", err, test.want)
			}
		})
	}
}

func TestClientTimeout(t *testing.T) {
	t.Parallel()
	server := httptest.NewServer(nethttp.HandlerFunc(func(w nethttp.ResponseWriter, r *nethttp.Request) {
		select {
		case <-r.Context().Done():
		case <-time.After(2 * time.Second):
		}
	}))
	t.Cleanup(server.Close)

	for _, test := range []struct {
		name    string
		timeout any
	}{
		{name: "a number of seconds", timeout: 0.02},
		{name: "a duration string", timeout: "20ms"},
	} {
		t.Run(test.name, func(t *testing.T) {
			client, err := pkg.NewClient(context.Background(), map[string]any{"timeout": test.timeout})
			if err != nil {
				t.Fatalf("NewClient: %v", err)
			}
			if _, err := client.Get(context.Background(), server.URL); err == nil {
				t.Fatal("Get answered a server that never responds")
			}
		})
	}
}
