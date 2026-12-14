---
paths: "**/*.go"
---

# Go rules

These rules apply to the Go code, together with `principles.md`, `testing.md` and
`dependencies.md`. The reasons are in the docs of `docs/`.

## Configuration and client input

1. If a configuration value is not valid, panic at boot, with the one message format of boot errors
   (`bootPanic` in `strict.go`). Do not return an error from an option and do not log a warning
   with a default, because the server then starts with a wrong configuration
   (`docs/configuration.md`).
2. Never panic on client input. Answer invalid client input with a 4xx status, except where the RFC
   says that a server must ignore the header.

## Headers and caching

1. A middleware that sets a response header follows the header ownership rule: the handler can
   override it, and `Vary` is merge only (`docs/headers.md`).
2. `Cache` sets the policy for a status below 400, and `ErrorCache` for an error status
   (`docs/caching.md`). Do not set `Cache-Control` for an error in another middleware.

## Form

1. Use the standard library first: `net/http` and `context`.
2. `make lint` reports 0 issues. If a linter is wrong for one case, add an exclusion to
   `.golangci.yml` with a comment that gives the reason. Do not add an exclusion to hide a defect.
3. Never log a secret, a token, a cookie value or an `Authorization` header. Pass a header, a query
   or a form to a log through `internal/redact`.
4. Keep the hot path within the allocation ceilings of `test/perf` (`make allocs`).
