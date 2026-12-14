---
title: Header ownership
description: A handler can override a response header that a middleware set; Development mode logs the conflict; Vary is merge only.
status: implemented
updated: 2026-12-13
tags: [headers, middleware, vary, cors]
related:
  - caching.md
  - configuration.md
---

# Header ownership

Middlewares such as `Cache`, `Secure`, `RequestId` and CORS set response headers before the handler
runs. A handler can also write the same header. This doc gives the rule for the case where both
write it.

## Rule

1. The handler can override a header that a middleware set. The last writer wins.
2. In Development mode (`WithMode(Development)`), the library tracks which writer owns each header.
   When a handler overrides a middleware header, the library logs a warning with the header name,
   the route and both values. It does not panic.
3. In Production mode, the library does not track owners, so it adds no cost.
4. `Vary` is merge only. A handler adds members, and it cannot remove a member or replace the list
   (RFC 9110 §12.5.5).

The README recommends `WithMode(Development)` for development and tests.

## Decisions

- **The last writer wins, with a warning in Development mode (2026-11-03).** The handler keeps full
  control of a header, and developers see the conflict in Development mode. This rule replaces an
  earlier rule where the middleware value always won. Rejected alternatives:
  - The middleware value always wins, and the handler write is ignored: a handler cannot correct a
    value that a middleware set, and the rule hides the conflict.
  - Panic on any override in both modes: a panic in Production turns a valid handler write into an
    outage.
  - Track owners in Production too: it adds cost to every request for a case that is a developer
    error.
- **Trade-off.** In Production, a conflict is silent. A developer who does not use Development mode
  can miss an override.

## References

- RFC 9110 §16.3 (field extensibility) and §12.5.5 (`Vary`).
- Fetch §3.2.5 (the CORS headers).
