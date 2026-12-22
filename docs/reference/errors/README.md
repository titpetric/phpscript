# Errors

| PHP language-reference feature | Status                | Notes                                                                                                                                                                   |
|--------------------------------|-----------------------|-------------------------------------------------------------------------------------------------------------------------------------------------------------------------|
| Parse errors                   | Compatibility         | The parser rejects invalid source with a line-oriented error.                                                                                                           |
| Runtime errors                 | Partial compatibility | The runtime models failures as Go errors, and script code can catch them.                                                                                               |
| PHP error levels and handlers  | Partial compatibility | The `E_*` constants exist and `set_error_handler()` is a registered no-op. `trigger_error()` validates its user level and records the message on the error path; `E_USER_ERROR` ends the script, and no notice, warning or reporting-level semantics exist. |
| Error-control operator         | Won't build           | `@` does not suppress failures. See [Design decisions](../../design.md#wont-build).                                                                                     |
| Host error callback            | phpscript extension   | `Runtime.OnError` consumes statement errors after invoking the callback.                                                                                                |
| Errors from outside the script | phpscript extension   | `Runtime.RecordError` reports a failure no `try`/`catch` can reach.                                                                                                     |

phpscript uses one error path for explicit `throw` statements and errors returned by Go-backed functions. It does not model PHP notices, warnings, recoverable errors, or configurable reporting levels.

## Handling errors

Use `try` and `catch` for failures script code can recover from. The runtime returns an uncaught failure to the Go host. See [Exceptions](../exceptions/README.md).

Installing `Runtime.OnError` changes that propagation: the runtime passes each non-exit statement error to the callback, and execution continues. The runtime consumes the error at that point. The callback can prevent an enclosing script `try`/`catch` from seeing it.

## Errors a script cannot catch

Some failures belong to the request and not to the script: a body larger than `post_max_size`, a file part larger than `upload_max_filesize`. They happen before the first statement runs. There is no statement to wrap in `try`/`catch`, and nothing throws. A script sees only the result: an empty `$_POST` and `$_FILES`, or an `UPLOAD_ERR_INI_SIZE` entry in `$_FILES`.

A Go host sees the reason. `Runtime.RecordError` receives the errors. The call records the error on the request trace, where it shows up in the debug front end in a `php error` span, and passes it to a handler installed with `Runtime.OnError`. `Context.Errors` holds the same list, for a host that would rather answer the request itself, with a 413 say, than run the script at all.

```go
rt.OnError(func(err error) { log.Printf("request: %v", err) })
request := runner.FromRequestOptions(r, options) // records what the body got wrong
request.Register(rt)                             // reports it through rt.RecordError
```
