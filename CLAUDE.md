# ehttp — project notes for Claude Code

ehttp is a Go HTTP framework and client with an API close to Express, on the standard library
`net/http` (module `github.com/is-equal/ehttp`). Start at `README.md` and `docs/index.md`;
read the doc of an area before a larger change in it.

## Layout
- Root package `ehttp`: router, server, request, response writer, client, proxy, breaker, CORS.
- `middleware/`: the middlewares (secure, body limit, timeout, recover, cache, error cache, ETag,
  request ID, log and others).
- `internal/`: test helpers (`ehttptest`, `fixtures`) and private packages (`etag`, `hook`,
  `redact`).
- `test/`: conformance, golden, lifecycle, security and perf tests; `test/docker/` runs the
  benchmarks.
- `examples/`: a runnable server and client.
- `docs/`: living documentation, one doc per area (`docs/conventions.md`).

## Commands

| Task | Command |
|---|---|
| Acceptance check (test, allocs, lint, vuln, known bugs) | `make check` |
| Tests in pending mode (an open bug is a skip, a fixed bug with a marker fails) | `make test` |
| Tests in the red view (each open bug fails) | `make tdd` |
| The list of open bugs by name | `make known-bugs` |
| Allocation ceilings | `make allocs` |
| Lint (must report 0 issues) | `make lint` |
| Known vulnerabilities | `make vuln` |
| Fuzz targets (`FuzzRouterMatch`, `FuzzParseRange`, `FuzzAccepts`, `FuzzVary`, `FuzzCorsOrigin`) | `make fuzz` |
| Benchmarks in Docker | `make bench` |
| Write the golden files again | `make golden-update` |

Run `make check` before each commit. Do not disable a lint rule or a test to get a pass; correct
the code.

## Conventions
- Code follows `.claude/rules/principles.md`. Go code also follows `.claude/rules/go.md`.
- Docs, comments, commits and logs are in plain English and follow `.claude/rules/writing.md`.
- Tests protect behavior and RFC rules, not coverage: follow `.claude/rules/testing.md`.
- Dependencies follow `.claude/rules/dependencies.md`. ehttp is a library, so each dependency is
  also a dependency of every user.
- Conventional Commits. Scopes: `router`, `server`, `client`, `breaker`, `cache`, `middleware`,
  `test`, `build`. No AI attribution trailers. Main branch: `main`.
- Docs are living documents (no ADRs): when code or a decision changes, update the doc of that area
  in the same change — content, its `## Decisions` section, and frontmatter `status`/`updated`.
  Frontmatter schema in `docs/conventions.md`.
- Rules and decisions live in the repository (this file, `.claude/rules/`, `docs/`), not only in an
  assistant's memory. When the owner gives a new rule or decision, write it here or in the doc that
  it is about, in the same change.
- `.claude/rules/principles.md` applies to every language. A rule for one language or file type goes
  in its own file in `.claude/rules/` with a `paths:` frontmatter, so that it loads only for those
  files.
- Local, machine-specific notes live in `.claude/local/` (git-ignored). Never commit anything from
  there, nor `.claude/settings.local.json`, `.claude/skills/` or `HANDOFF.md`.

## Review areas
A change in one of these areas gets an independent review before it is done:

| Area | Parts |
|---|---|
| Request parsing (the fuzz targets) | router match, `Range`, `Accept`, `Vary` and CORS origin parsing |
| Security middleware | `secure`, `body-limit`, `timeout`, `recover` |
| Concurrency and shared state | `breaker`, `cache`, `error-cache` |
| The HTTP client and the server lifecycle | `client.go`, `server.go` |

## Communication
- Lead with the answer, then the details.
- Show diffs, not descriptions.
- Flag risks before acting, not after.
- Say "I don't know" when you don't know.
- Keep summaries short and scannable.

## Rules
- Never invent requirements. Ask before you assume.
- No secrets in code or logs.
- Nothing is deleted, pushed or deployed without approval.

@.claude/local/CLAUDE.md
