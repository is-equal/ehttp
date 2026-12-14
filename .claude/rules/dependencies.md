# Dependency rules

Every library, framework and tool is code that we must read, update and trust. Choose few, choose
the ones that most teams use, and keep them current.

## Before you add a dependency

1. Add a dependency only in the same change as the first code that uses it. Do not add one for a
   future need.
2. Check that the standard library or a dependency that we already use cannot do the job.
3. Prefer the market standard: the official module of the framework, or the library that most
   projects in that ecosystem use. Do not choose a new or popular-this-month library, because a
   small user base means fewer fixes, fewer answers and less value in a job interview.
4. Check that it is maintained: a release in the last 12 months, more than one maintainer or a
   company behind it, and issues that get answers.
5. Check its known vulnerabilities in the ecosystem's advisory database (GitHub Advisory Database,
   OSV) for the version that you add.
6. Check that the license allows our use (MIT, Apache-2.0, BSD and similar).
7. Use the latest stable version. Do not use alpha, beta, milestone or release-candidate versions.
8. Write the reason for a new dependency in the commit message and, if it is a design decision, in
   the `## Decisions` section of the doc that covers it.

## Keep dependencies current

1. Keep each version in one place: `go.mod` for modules, the `Makefile` for the tools that it runs
   (`golangci-lint`, `govulncheck`, `benchstat`), and the workflow file for each GitHub Action.
2. Pin exact versions and commit `go.sum`, so that every build uses the same code. Pin each GitHub
   Action to a commit SHA with its tag in a comment.
3. Run `make vuln` before a release and when you change versions.
4. If an advisory affects a version that we use, update it before other work.
5. Remove a dependency when nothing uses it.

## References

- OWASP Top 10, A06 Vulnerable and Outdated Components:
  https://owasp.org/Top10/A06_2021-Vulnerable_and_Outdated_Components/
- OpenSSF, "Concise Guide for Evaluating Open Source Software":
  https://best.openssf.org/Concise-Guide-for-Evaluating-Open-Source-Software
