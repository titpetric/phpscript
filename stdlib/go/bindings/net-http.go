package bindings

import (
	"net"
	"net/http"

	"github.com/titpetric/phpscript/internal/httpserve"
	"github.com/titpetric/phpscript/runner"
	"github.com/titpetric/phpscript/stdlib/go/gobind"
)

func init() {
	runner.RegisterNamespace(gobind.Namespace("net/http"), func(rt *runner.Runtime) {
		gobind.For("net/http").
			// Runtime\Go\Net\HTTP\Get issues a GET to $url and returns the response.
			Bind("Get", http.Get).
			// Runtime\Go\Net\HTTP\Head issues a HEAD to $url and returns the response.
			Bind("Head", http.Head).
			// Runtime\Go\Net\HTTP\Post issues a POST of $body to $url.
			Bind("Post", http.Post).
			// Runtime\Go\Net\HTTP\NewRequest builds a request for $method and $url, with $body or null.
			Bind("NewRequest", http.NewRequest).
			// Runtime\Go\Net\HTTP\NewServeMux returns an empty mux.
			Bind("NewServeMux", http.NewServeMux).
			// Runtime\Go\Net\HTTP\ListenAndServe listens on $addr with $handler until the run ends.
			Bind("ListenAndServe", func(addr string, handler http.Handler) error {
				listener, err := net.Listen("tcp", addr)
				if err != nil {
					return err
				}
				return httpserve.Serve(rt.Context(), listener, handler)
			}).
			// Runtime\Go\Net\HTTP\Serve answers requests on $listener with $handler until the run ends.
			Bind("Serve", func(listener net.Listener, handler http.Handler) error {
				return httpserve.Serve(rt.Context(), listener, handler)
			}).
			// Runtime\Go\Net\HTTP\StatusText returns the text of status code $code, or the empty string.
			Bind("StatusText", http.StatusText).
			// Runtime\Go\Net\HTTP\Error answers $w with status $code, its text from $msg.
			Bind("Error", http.Error).
			// Runtime\Go\Net\HTTP\NotFound answers $w with net/http's 404 text.
			Bind("NotFound", http.NotFound).
			// Runtime\Go\Net\HTTP\CanonicalHeaderKey returns $s in the canonical spelling of a header name.
			Bind("CanonicalHeaderKey", http.CanonicalHeaderKey).
			// Runtime\Go\Net\HTTP\DetectContentType reports the MIME name of the first bytes of $data.
			Bind("DetectContentType", http.DetectContentType).
			// Runtime\Go\Net\HTTP\ParseTime reads $text in any of three HTTP time formats.
			Bind("ParseTime", http.ParseTime).
			Bind("MethodGet", http.MethodGet).
			Bind("MethodHead", http.MethodHead).
			Bind("MethodPost", http.MethodPost).
			Bind("MethodPut", http.MethodPut).
			Bind("MethodPatch", http.MethodPatch).
			Bind("MethodDelete", http.MethodDelete).
			Bind("StatusOK", http.StatusOK).
			Bind("StatusCreated", http.StatusCreated).
			Bind("StatusNoContent", http.StatusNoContent).
			Bind("StatusMovedPermanently", http.StatusMovedPermanently).
			Bind("StatusFound", http.StatusFound).
			Bind("StatusNotModified", http.StatusNotModified).
			Bind("StatusBadRequest", http.StatusBadRequest).
			Bind("StatusUnauthorized", http.StatusUnauthorized).
			Bind("StatusForbidden", http.StatusForbidden).
			Bind("StatusNotFound", http.StatusNotFound).
			Bind("StatusTooManyRequests", http.StatusTooManyRequests).
			Bind("StatusInternalServerError", http.StatusInternalServerError).
			Bind("StatusBadGateway", http.StatusBadGateway).
			Bind("StatusServiceUnavailable", http.StatusServiceUnavailable).
			// The two classes no bound signature reaches.
			Type(http.Client{}).
			Type(http.Server{}).
			Register(rt)
	})
}
