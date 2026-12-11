package ps_test

import (
	nethttp "net/http"
	"net/http/httptest"
	"testing"
)

func TestAnswerTracker(t *testing.T) {
	t.Parallel()
	for _, test := range []struct {
		name    string
		handler string
		status  int
		body    string
	}{
		{
			name:    "an echo becomes the response",
			handler: `echo "echoed";`,
			status:  nethttp.StatusOK,
			body:    "echoed",
		},
		{
			name:    "a writer call becomes the response",
			handler: `$w->write("written");`,
			status:  nethttp.StatusOK,
			body:    "written",
		},
		{
			name:    "a throw before the response is a 500",
			handler: `throw new Exception("detonated");`,
			status:  nethttp.StatusInternalServerError,
			body:    "Internal Server Error\n",
		},
		{
			name:    "a throw after an echo keeps the body",
			handler: `echo "half"; throw new Exception("detonated");`,
			status:  nethttp.StatusOK,
			body:    "half",
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			_, handler := serveScript(t, `<?php
$mux = new HTTP\Mux();
$mux->handle("GET /", function ($w, $r) { `+test.handler+` });
define("MUX", $mux);
`)
			response := httptest.NewRecorder()
			handler.ServeHTTP(response, httptest.NewRequest(nethttp.MethodGet, "/", nil))
			if response.Code != test.status {
				t.Errorf("status = %d, want %d", response.Code, test.status)
			}
			if got := response.Body.String(); got != test.body {
				t.Errorf("body = %q, want %q", got, test.body)
			}
		})
	}
}
