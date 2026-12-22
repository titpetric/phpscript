# Request routing

The phpscript runtime contains a routing helper that turns PHP files into `net/http` handlers. It keeps the server shell and shared services in Go, while PHP owns small endpoint behavior.

When `routes.enabled` is true in the active configuration, `phpscript server [directory]` scans the PHP source tree for `// @route` comments and registers those files as HTTP handlers. Without a directory argument it scans the current directory. Pass a custom configuration with `-f config.yml`. Otherwise it reads the embedded defaults.

```sh
phpscript server ./my-app
```

The server also serves only the application's `public/` directory directly. Route files belong outside `public/`. The scan skips annotations under `public/`.

```yaml
routes:
  enabled: true
```

The route test fixture uses this source tree:

```text
tests/fixtures/routing/
├── kv/
│   ├── get.php
│   └── post.php
├── stats.php
└── upload.php
```

A PHP comment declares the route:

```php
<?php

// @route GET /kv/{key}

$shm = new SharedMemory;

echo $shm->get($_REQUEST["key"]);
```

A route without a method registers both GET and POST. The annotation names explicit methods such as PUT or DELETE. HEAD and OPTIONS get no specific handling. Bind them explicitly.

### Path parameters

Each of these forms arrives in `$_REQUEST` under the declared name, except `{$}`, which matches the end of the path:

| Form            | Matches                          | `$_REQUEST`                                                   |
|-----------------|----------------------------------|---------------------------------------------------------------|
| `{key}`         | one path segment                 | `$_REQUEST["key"]`                                            |
| `{pathname...}` | the remaining segments, joined   | `$_REQUEST["pathname"]` is `docs/2026/report.pdf`             |
| `{id:[0-9]+}`   | one segment matching the pattern | `$_REQUEST["id"]`, and a segment that does not match is a 404 |
| `{$}`           | only the end of the URL          | none                                                          |

`{$}` is the end-of-path terminator from [`net/http`](https://pkg.go.dev/net/http): "The special wildcard {$} matches only the end of the URL. For example, the pattern "/{$}" matches only the path "/", whereas the pattern "/" matches every path." An `http.ServeMux` host adds it to a bare `// @route GET /` route; any other pattern that must end there writes it out.

A name is letters, digits and underscores. The scan refuses anything else: the route is not registered, the server logs it at boot with the file it came from, and `phpscript lint` reports it with a line number. There is no default-value syntax and `{module=users}` is an authoring error.

The bundled server enforces the regex constraint and routes with [chi](https://github.com/go-chi/chi). An application registering these routes on a standard library `http.ServeMux` gets the parameter without the constraint: `ServeMux` has no regex constraint, and rejecting the route there would make the same annotation valid or invalid depending on the host. Constrain in PHP too when the check must hold either way.

PHP endpoint files handle:

- route declarations with `// @route METHOD /path/{param}`
- path params from `$_REQUEST`
- query and form data from `$_GET` and `$_POST`
- host-provided bindings such as `SharedMemory`
- response bodies with `echo`

## Shared host state

Each HTTP request runs on a VM from the site's `runner.SessionPool`, reset between requests: no value a request wrote survives into the next, and the pool registers the standard library once per VM, not once per request. Host applications can bind Go values into the VM for shared process state or services. The example fixture under `tests/fixtures/routing` uses `SharedMemory`, a Go struct registered as the PHP class `SharedMemory`, for a small key/value store and counters:

- `POST /kv/{key}` writes `$_POST["value"]` into shared memory.
- `GET /kv/{key}` reads the value back.
- `GET /stats/{counter}` reads request counters maintained with `incr()`.
- `POST /upload` reads a file part out of `$_FILES`.

The write endpoint looks like this:

```php
<?php

// @route POST /kv/{key}

$shm = new SharedMemory;
$shm->incr("requests");
$shm->incr("post");
$shm->set($_REQUEST["key"], $_POST["value"]);

echo "ok";
```

The read endpoint mirrors it:

```php
<?php

// @route GET /kv/{key}

$shm = new SharedMemory;
$shm->incr("requests");
$shm->incr("get");

echo $shm->get($_REQUEST["key"]);
```

And the stats endpoint proves that requests share the same Go-side state:

```php
<?php

// @route GET /stats/{counter}

$shm = new SharedMemory;

echo $shm->count($_REQUEST["counter"]);
```

Example session:

```sh
curl -d value=bar http://localhost:8080/kv/foo
# ok
curl http://localhost:8080/kv/foo
# bar
curl http://localhost:8080/stats/requests
# 2
```

The bundled server loads annotated PHP routes alongside the public web root. Embedding `route.Service` from Go lets applications add capabilities such as shared memory, database handles, metrics, or other request-wide services.

```go
shm := core.NewSharedMemory()

routes := annotations.NewRoute(os.DirFS(root),
	annotations.WithExcludedDirectory("public"),
	annotations.WithRuntimeFunc(func(rt *runner.Runtime) {
		rt.SetContext(core.SharedMemoryContext(rt.Context(), shm))
		rt.RegisterConstructor("SharedMemory", core.NewSharedMemoryBinding)
	}),
)

if err := routes.Mount(ctx, router); err != nil {
	return err
}
```

`annotations.Route` scans the filesystem it receives and registers a handler per annotation. `Mount` attaches them to a router the host owns, which is also where `phpscript server` puts them. Go owns route registration, synchronization, durable services, and bindings. Every request takes a pooled PHP runtime that a reset clears between requests, but `new SharedMemory` resolves to the same Go `shm` value.

## References

- [`annotations.Route`](https://pkg.go.dev/github.com/titpetric/phpscript@main/annotations#Route)
- [`http.ServeMux`](https://pkg.go.dev/net/http#ServeMux)
- [Route fixtures](../../tests/fixtures/routing)
