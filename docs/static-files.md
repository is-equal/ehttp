---
title: Static files and their ETag
description: SendFile sends a strong ETag built from the modification time in nanoseconds and the size, which does not depend on the time zone.
status: implemented
updated: 2026-12-13
tags: [static-files, etag, sendfile, headers]
related:
  - headers.md
  - caching.md
---

# Static files and their ETag

`SendFile` sends a strong `ETag` in the form `"<hex UnixNano>-<hex size>"`, as nginx does.

1. The value uses the modification time in nanoseconds. It has no `W/` prefix and no file name.
2. It does not depend on the time zone, so the same file gives the same tag on every server.
3. The strong tag enables `If-Match` and `If-Range` for files.
4. `HEAD` returns the same `ETag` as `GET`.
5. A rewrite of the file changes the `ETag`.

## Limit

The tag is only as strong as the modification time. A rewrite with the same size in the same file
system tick keeps the tag. Tools that restore the modification time, for example `rsync -t`,
`touch -d` and container image layers, also keep the tag. nginx has the same limit. The `SendFile`
documentation states it.

## Decisions

- **A strong ETag from the time and the size (2026-11-03).** The earlier weak tag used the file name,
  the modification time as text and the size. The text of the time depends on the time zone of the
  server, and a weak tag cannot be used for `If-Match` or `If-Range`. Rejected alternatives:
  - A weak ETag with the file name and the time text: it depends on the time zone and it cannot be
    used for `If-Match`.
  - A hash of the file content: it reads the whole file on each request, which costs I/O and CPU.
  - `Last-Modified` only, no ETag: `Last-Modified` has a resolution of one second, and it cannot
    support `If-Match`.

## References

- RFC 9110 §8.8.1 (`ETag`), §8.8.3 (opaque validators), §8.8.3.1 (a validator with sub-second
  resolution), §13.1.1 (`If-Match`), §13.1.5 (`If-Range`).
- `sendfile-etag_test.go` checks the tag across time zones, and that `HEAD` equals `GET`.
