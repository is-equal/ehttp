---
title: Strict configuration at boot
description: A configuration error panics at boot with one message format; client input never panics and gets a 4xx answer.
status: implemented
updated: 2026-12-14
tags: [configuration, boot, server, router, middleware]
related:
  - headers.md
  - caching.md
---

# Strict configuration at boot

A configuration mistake stops the process at start, so it does not reach a user. Client input is a
different case: a client can send any value, and a panic on client input is a denial of service.

## Configuration

Invalid configuration panics at boot. All boot errors use one message format (`bootPanic` in
`strict.go`). The checks cover:

| Item | Error |
|---|---|
| Port | A port that is not valid |
| Route | A duplicate route by shape: a parameter name does not change the shape |
| Route method | A method outside `GET`, `HEAD`, `POST`, `PUT`, `PATCH`, `DELETE`, `OPTIONS`, `CONNECT` and `TRACE` |
| `Timeout` | A duration of zero or less |
| Cache | A negative duration |
| Templates | A pattern that `html/template` cannot load |
| CORS | A configuration that is not valid |
| `WithErrorHandler` | A nil handler |
| `RequestIdFromProxy` | A header name that is not a token (RFC 9110 §5.1) |

## Client input

Client input never causes a panic. Invalid client input gets a 4xx response, except where the RFC
says that a server must ignore the header (RFC 9110 §13.1.3, §14.2).

## Decisions

- **Panic at boot for a configuration error (2026-11-03).** The server must not start with a wrong
  configuration. Rejected alternatives:
  - Return an error from each option: the developer can ignore the error, and the server starts
    with a wrong configuration.
  - Log a warning and use a default: the default hides the mistake, which is the silent failure that
    this rule prevents.
- **A closed list of methods (2026-11-03).** WebDAV and other methods outside the list do not work.
  The owner accepted this change. A developer who needs such a method must use a different route.

## References

- RFC 9110 §9.1 (method names) and §9.3 (method definitions).
- RFC 9110 §13.1.3 and §14.2 (client headers that a server must ignore).
- The boot checks are tested in the unit tests of the server and the middleware.
