---
title: Documentation index
description: The map of the ehttp docs, one doc per area of the library.
status: implemented
updated: 2026-12-14
tags: [index]
related:
  - conventions.md
---

# Documentation index

The user guide is [README.md](../README.md). These docs describe the design of each area and the
reasons for it.

| Doc | Area |
|---|---|
| [conventions.md](conventions.md) | Code, commits, docs and the frontmatter schema |
| [configuration.md](configuration.md) | Strict configuration at boot, and client input that never panics |
| [headers.md](headers.md) | Who owns a response header: a middleware or the handler |
| [caching.md](caching.md) | `Cache` and `ErrorCache`: the cache policy of each status |
| [static-files.md](static-files.md) | `SendFile` and its strong `ETag` |
| [errors.md](errors.md) | The error answers, the error handler, the log of `Recover` and the errors of `net/http` |
| [request-id.md](request-id.md) | `RequestId`: a new id, or the id of a trusted proxy |
