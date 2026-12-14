---
title: Conventions
description: Repository conventions: languages, commit style, documentation rules and frontmatter schema.
status: implemented
updated: 2026-12-13
tags: [conventions, docs, git]
related:
  - index.md
---

# Conventions

## Code
- All code follows the [principles of code](../.claude/rules/principles.md) and the
  [Go rules](../.claude/rules/go.md).
- Docs, comments, commit messages and developer logs follow the
  [writing rules](../.claude/rules/writing.md).
- Go code uses `gofmt`. `make lint` runs golangci-lint with `.golangci.yml` and must report 0
  issues.

## Commits
- [Conventional Commits](https://www.conventionalcommits.org/). Scopes: `router`, `server`,
  `client`, `breaker`, `cache`, `middleware`, `test`, `build`.
- Run `make check` before each commit.

## Documentation
- Docs are **living documents**: they describe the library as it is (and as planned), not a log of
  past decisions. When the code or a decision changes, update the doc of that area in the same
  change.
- Each doc keeps its rationale in a `## Decisions` section: what we chose, why, the alternatives
  that we rejected, and the trade-offs.
- Each doc gives the RFC section for each rule of HTTP that it describes.
- Every doc starts with YAML frontmatter:

```yaml
---
title: Short title
description: One sentence on what this doc covers (used for search).
status: planned | in-progress | implemented | deprecated   # state of what the doc describes
updated: 2026-12-13
tags: [area, topic]
related:
  - other-doc.md                                            # paths relative to docs/
---
```

- Find docs by metadata, for example `grep -rl "tags:.*cache" docs` or `grep -r "^description:" docs`.
- Add each new doc to [index.md](index.md).
