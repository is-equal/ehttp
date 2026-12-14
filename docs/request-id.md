---
title: Request id
description: RequestId makes a new id for each request and keeps an incoming id only from a trusted proxy, with an optional X-Cloud-Trace-Context parser.
status: implemented
updated: 2026-12-14
tags: [request-id, middleware, proxy, logging, security]
related:
  - headers.md
  - errors.md
---

# Request id

`middleware.RequestId` (`middleware/request-id.go`) gives each request an id. It sets the
`X-Request-Id` header of the request, which `req.Logger()` reads as the field `request_id`, and the
`X-Request-Id` header of the response (an owned header, `docs/headers.md`).

## Rules

`req.Logger()` reads the request header. So a log entry made before `RequestId` runs still has
the `X-Request-Id` of the client as `request_id`. The same is true on a server without
`RequestId`. The logger applies rule 5 to that value (`Request.newLogger` in `request.go`,
`internal/requestid`): an id that is not valid gives no `request_id` field. Put `RequestId` before
the middlewares that log.

1. By default, each request gets a new UUIDv4 (RFC 9562 §5.4). An `X-Request-Id` from the client
   is ignored.
2. `RequestIdFromProxy(name)` keeps the id in the header `name` only when the direct peer is a
   trusted proxy. The check is `Request.trustedPeer` (`proxy.go`), the same check as for
   `X-Forwarded-*`, set with `WithTrustedProxies`. The middleware package reaches it through
   `internal/hook` (`TrustedPeer`).
3. `RequestIdFromProxy` needs `WithTrustedProxies`. Without it, no peer is trusted, and each
   request gets a new id. `Request.logIgnoredProxyID` (`proxy.go`, reached through `internal/hook`
   as `LogIgnoredProxyID`) logs the ignored header:
   - If the server has no trusted proxy and the mode is Development, it logs the warning
     `ehttp: RequestIdFromProxy ignored the header, because the server has no trusted proxy`, with
     the fix.
   - Else it logs the debug entry `ehttp: ignored forwarded header`, as for `X-Forwarded-*`.
4. The proxy must overwrite the header of the client. If the proxy passes the header of the
   client through, the client chooses its id, and the middleware cannot see it. Check this in the
   documentation of your proxy, also for `X-Cloud-Trace-Context`: Google Cloud says that the
   propagation depends on the service (see References).
5. An incoming id is kept only with 1 to 128 characters, all in `[A-Za-z0-9._-]`. Any other id is
   replaced by a new one, because the id goes to the logs and to a response header.
6. For the name `X-Cloud-Trace-Context`, the value is `TRACE_ID/SPAN_ID;o=OPTIONS`. The id is
   `TRACE_ID`: 32 hexadecimal characters, not all zero (an all-zero trace ID is invalid, W3C Trace
   Context §3.2.2.3). The span and the options can be absent.
7. A `name` that is not a field name token (RFC 9110 §5.1) panics at boot.

## Decisions

- **A new id by default (2026-12-14).** A client that chooses its request id can make its requests
  look like the requests of another user in the logs, or reuse the id of a real request. This is a
  behavior change: before, a valid `X-Request-Id` from any client was kept. Rejected alternative:
  keep a valid client id by default. The length and character check stops header injection, not a
  chosen id.
- **Trust comes from the peer, not from the header (2026-12-14).** Only the proxy list of the server
  says which peer is a proxy, so the rule for an id is the rule for `X-Forwarded-*`. One list means
  one place to change when the proxy ranges change.
- **The header name is a parameter (2026-12-14).** Load balancers use different headers:
  `X-Request-Id` (nginx, Envoy) and `X-Cloud-Trace-Context` (Google Cloud), for example.
  Only `X-Cloud-Trace-Context` has a parser, because its value is not an id alone: it also carries
  the span and the options. A value of another header is kept as one id when it passes rule 5.
- **The logger checks the form of the id, not its source (2026-12-14).** OWASP Logging Cheat Sheet:
  validate data from another trust zone before it goes to a log, and limit its size. A valid id
  that the client chose still reaches the log on a server without `RequestId`. Rejected alternative:
  a public `SetRequestID` that is the only source of the logger. It breaks a middleware that sets
  the header, and chi, Echo, gin-contrib/requestid and Rails all keep a client id.
- **A warning in Development for a server with no trusted proxy (2026-12-14).** The developer asked
  for the id of the proxy and the server can never keep it. The warning is not for an untrusted
  peer of a server with trusted proxies, because a client then controls the number of warnings.
  It is not a panic at boot, because the middleware does not see the server when it is made.
- **A header with many values has no special rule (2026-12-14).** The middleware reads the first
  field line as one value, as chi, Echo and gin-contrib/requestid do. A plain id with a comma fails
  rule 5. For `X-Cloud-Trace-Context`, the parser keeps the first `TRACE_ID`. Rejected alternative: a new id for more than one field line or a comma list. No other
  framework has that rule, and rule 4 already puts the duty on the proxy.

## References

- RFC 9110 §5.1 (field names) and §5.6.2 (tokens).
- RFC 9562 §5.4 (UUID version 4).
- Google Cloud, "Trace context":
  https://cloud.google.com/trace/docs/trace-context
- W3C Trace Context §3.2.2.3 (trace-id): https://www.w3.org/TR/trace-context/#trace-id
