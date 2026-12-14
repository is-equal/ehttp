---
title: Cache and ErrorCache
description: Cache sets Cache-Control for statuses below 400; ErrorCache sets it per error status from a fixed RFC table, with no-store for statuses that a cache must not store.
status: implemented
updated: 2026-12-13
tags: [cache, middleware, headers, errors]
related:
  - headers.md
  - configuration.md
---

# Cache and ErrorCache

`Cache` and `ErrorCache` both set `Cache-Control`. Error responses need a different policy from
success responses: some error statuses are cacheable by default, some must never be stored, and a
client-specific status must not be shared between clients.

## Rules

1. `Cache(d)` applies only to a response with a status below 400.
2. `ErrorCache` sets the policy of an error response by status:

   | Status | Default policy |
   |---|---|
   | 404, 405, 410, 414, 501 | The default lifetime, because RFC 9110 §15.1 makes them heuristically cacheable |
   | 428, 429, 431, 511 | Always `no-store`, because RFC 6585 says a cache must not store them |
   | Each other 4xx and 5xx | `no-store`, unless `ErrorCacheStatus` sets a lifetime |

3. `ErrorCacheStatus` on 428, 429, 431 or 511 panics at boot ([configuration.md](configuration.md)).
4. For 401, 403 and 407 with a lifetime, the library always sends `private`.
5. A `Cache-Control` header that the handler set wins.
6. `ErrorCache(0)` sets `no-store`.
7. Only one shared cache writer runs for each request. The writer closest to the handler decides
   for each status group.
8. The 503 response of `Timeout` has no `Cache-Control` header (RFC 9110 §15.6.4: 503 is not
   heuristically cacheable).

The README documents the table and the order of the shared writers.

## Decisions

- **Separate policies for success and error statuses (2026-11-03).** Error responses follow the RFC
  rule of each status, client-specific errors are not shared, and an invalid status setting is a
  boot error. Rejected alternatives:
  - `Cache` applies to all statuses: it stores client-specific errors and error pages without a
    policy.
  - A default lifetime for all error statuses: a shared cache must not store 401, 403, 429 and 503.
  - `Timeout` sets `no-store` on its 503: the cache policy belongs to `ErrorCache`, and 503 is not
    heuristically cacheable, so no header is necessary.
- **Trade-off.** The table is fixed in the library. A developer who wants a different policy sets
  it by status with `ErrorCacheStatus`.

## References

- RFC 9110 §15.1 (heuristically cacheable statuses), §15.5.6 (405), §15.6.4 (503).
- RFC 6585 §3 to §6 (428, 429, 431 and 511 must not be stored).
- RFC 9111 §3.5 (shared caches).
