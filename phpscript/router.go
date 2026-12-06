package phpscript

import (
	"net/http"
)

// Router mounts one handler at a net/http pattern.
type Router interface {
	Handle(pattern string, handler http.Handler)
}
