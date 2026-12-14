---
title: Error answers and error logs
description: The error answers that ehttp makes itself, the error handler that writes their body, what Recover logs, and where net/http errors go.
status: implemented
updated: 2026-12-14
tags: [errors, router, middleware, recover, logging, server]
related:
  - configuration.md
  - caching.md
  - request-id.md
---

# Error answers and error logs

## Error answers

ehttp makes some error answers itself, before or instead of the handler:

| Status | Source | Basis |
|---|---|---|
| 404 | The router: no route matches the path | RFC 9110 §15.5.5 |
| 405 | The router: a route matches the path, not the method. `Allow` lists the methods | RFC 9110 §15.5.6 |
| 400 | The router: a route parameter has a NUL or a backslash | RFC 9110 §15.5.1 |
| 403 | The router: a route parameter has a `..` part | RFC 9110 §15.5.4 |
| 403 | `Cors`: a refused preflight request | Fetch §3.2.3 |
| 400 | `WeakEtag`: an invalid `If-Match` or `If-None-Match` | RFC 9110 §13.1.1, §13.1.2 |
| 413 | `BodyLimit`: a `Content-Length` above the limit | RFC 9110 §15.5.14 |
| 503 | `Timeout`: the deadline passed and no header was sent | RFC 9110 §15.6.4 |
| 500 | `Recover`: a panic before the header was sent | RFC 9110 §15.6.1 |

Without an error handler, each answer is a status with no body. The 500 of `Recover` is the
exception: its body is `{"code":500,"message":"Internal Server Error"}`.

`WithErrorHandler(h)` (`server.go`) sets one `ErrorHandler` for the server
(`error-handler.go`):

```go
type ErrorHandler func(res *ResponseWriter, req *Request, status int)
```

The rules:

1. ehttp sets the status on `res` before it calls the handler, so `res.JSON(v)` sends that status.
2. Headers that ehttp set before stay, for example `Allow` on a 405 (RFC 9110 §15.5.6 requires
   it). The router sets `Allow` before it calls the error handler.
3. If the handler sends nothing, the status goes out with no body. The 500 of `Recover` is the
   exception: `Recover` then sends its JSON body, with the JSON `Content-Type` and the status 500.
   It sets the status again, because the handler can have set another one. A handler that sends
   nothing must set no header of a body, for example `Content-Type`. ehttp removes such a header
   only on the 500 of `Recover`, so on another status it goes out with no body.
4. The handler runs where the answer is made. A middleware outside that place sees the answer, as
   it sees the answer without a body. For example, `ErrorCache` outside `BodyLimit` sets the policy
   of the 413. `Recover` is the first middleware, so its 500 is seen only by the middlewares before
   it.
5. `Timeout` restores the request of its caller before it calls the handler. So `req.Context()` is
   not the expired one, and it also has no value that an inner middleware added, for example an
   authenticated user.
6. A call of `res.SendErrorStatus` inside the handler is `SendStatus`, so a handler can fall back
   to the answer with no body without a loop.
7. A panic in the handler is a panic of the request. On its own 500, `Recover` catches a panic of
   the handler, logs it like the first panic, and sends its JSON body. So the panic never reaches
   `net/http`. There are two exceptions. A panic with `http.ErrAbortHandler` goes on, because it
   aborts the response on purpose. After a panic of a handler that already sent a header,
   `Recover` aborts the connection with `http.ErrAbortHandler`, as for a route handler: the body
   is cut, and the client must not read it as complete.
8. `Recover` and `Timeout` remove the headers that describe the body of the failed handler before
   the error answer: `Content-Type`, `Content-Length`, `Content-Encoding`, `ETag` and
   `Last-Modified` (`middleware/error-answer.go`). These headers describe a body that is never
   sent (RFC 9110 §8). A stale `Content-Length` or `Content-Encoding` breaks the framing or the
   decoding of the error body. Before its JSON body, `Recover` removes them again, because the
   error handler can have set them.
9. `Cors` logs a refused preflight before it calls the handler, because a panic in the handler
   ends the request.
10. A nil handler panics at boot.

`res.SendErrorStatus(code)` sends a status of 400 to 599 through the handler. ehttp uses it for
each answer in the table, and a middleware of the application uses it for its own error answers.
Without a handler, or for a code below 400, it is `SendStatus`. The middleware package reaches the
handler from `Recover` through `internal/hook` (`SendErrorBody`), because `Recover` keeps its JSON
body when no handler is set.

A problem details handler (RFC 9457 §3):

```go
ehttp.WithErrorHandler(func(res *ehttp.ResponseWriter, req *ehttp.Request, status int) {
	res.Set(ehttp.HeaderContentType, "application/problem+json")
	res.JSON(map[string]any{"type": "about:blank", "title": http.StatusText(status), "status": status})
})
```

The answers that `SendFile` and `Redirect` make (404, 400, 500) do not use the handler, because
the handler of the route calls these methods and can check the case first.

## What Recover logs

`Recover` logs `panic recovered` at error level with:

| Field | Value |
|---|---|
| `panic_type` | The Go type of the panic value, for example `*errors.errorString` |
| `stack` | The stack of the goroutine |
| `panic` | The panic value, only with `RecoverWithValue()` |

The client never gets the panic value.

## Errors of net/http

`Listen` sets `http.Server.ErrorLog` to `zap.NewStdLogAt(logger, zap.ErrorLevel)`, where `logger`
is the server logger. `net/http` writes its own errors there: a TLS handshake error, an accept
error, or a panic that no middleware recovered. The message of a panic has the panic value, so put
`Recover` first. A scanner on the internet causes TLS handshake errors, so a public TLS server logs
some error entries that are not a fault of the application. These entries have no stack trace
(`Server.errorLog` in `server.go`), because a logger such as `zap.NewProduction` adds the stack of
the log adapter, not of the failure.

## Decisions

- **One error handler on the server, called by the framework (2026-12-14).** The error answers had
  no body, so an API that answers errors as problem details had a second format for these
  answers. Rejected alternatives:
  - A body per middleware option: each middleware gets its own option, and the router answers have
    no middleware to configure.
  - A fixed problem details body: the format of an error body is a choice of the application.
- **The default stays a status with no body (2026-12-14).** A body that the application did not ask
  for changes the bytes on the wire of every existing server.
- **`SendErrorStatus` is a method of `ResponseWriter` (2026-12-14).** The writer already carries the
  settings of the server for the request (templates, mode, redact list). A middleware gets the
  writer, so it needs no other API to reach the handler.
- **Recover logs the type, not the value (2026-12-14).** A panic value is often an error message
  with request data, for example a SQL error with a value, or a secret. The log is kept longer and
  read by more people than the request. The type and the stack find the place of the panic.
  `RecoverWithValue` is for development. This is a behavior change: before, the log had the field
  `panic` with the value.
- **net/http errors go to the server logger (2026-12-14).** Without `ErrorLog`, `net/http` writes to
  the standard `log` package, which is plain text on stderr and has no level. The error level is
  right because each message is a failed connection or request. Trade-off: TLS handshake errors of
  scanners also come at error level. Filter them in the log pipeline if they are noise.

- **The error answer drops the representation headers of the failed handler (2026-12-14).** The
  handler can set `Content-Length` or `Content-Encoding` and then fail. Without the removal, the
  error body goes out with the length or the coding of another body. Only `Recover` and `Timeout`
  remove them, because only they answer after the handler of the route ran. The other error
  answers in the table come before it. `Content-Language`, `Content-Location` and `Content-Range`
  stay, as before.

## References

- RFC 9110 §8 (representation data and metadata) and §8.8 (validators).
- RFC 9457 (problem details for HTTP APIs).
- RFC 9110 §15 (status codes) and §15.5.6 (`Allow` on 405).
- `net/http` `Server.ErrorLog`, and `zap.NewStdLogAt`.
