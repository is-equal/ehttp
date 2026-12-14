# Testing rules

A test exists to protect a behavior of the public API, an RFC rule or a security rule. A test that
fails when the behavior is still correct is a defect, because it costs time and teaches people to
ignore failures.

There is no coverage target. Coverage shows which code ran, not which rule is safe.

## What to test

1. Test each rule of the docs and each RFC requirement that the code claims, with the RFC section in
   the assertion basis (`ehttptest.Eq(t, "RFC 9110 §8.8.3", got, want)`).
2. Test the failure cases of security code: an oversized body, a timeout, a panic in a handler, an
   origin that CORS does not allow, a header that a client must not control.
3. Test a configuration error at boot: the panic and its message.
4. Test a bug before you fix it. The test shows the bug, then the fix makes it pass.

## Open bugs

1. Write the test of an open bug with `ehttptest.KnownBug(t, "<bug-name>", check)`. The name is a
   kebab-case description of the bug. The check asserts the correct behavior.
2. Keep setup (ports, fixtures, servers) outside the check, because a `Fatal` inside the check is
   reported as pending.
3. When the bug is fixed, remove the `KnownBug` wrapper in the same change, because `make test`
   fails on a fixed bug that still has its marker.

## How to test

1. Test through the public interface: a route on a real `Server`, a public method, or a pure
   function. Do not test private functions or the order of internal calls.
2. Assert the result that the rule is about: the status, the header, the body field. Do not compare
   a whole response when the rule is about one header. Golden files (`test/golden/`) are for output
   whose exact bytes are the contract.
3. Use real collaborators when they are fast and local: `httptest`, a real listener, a real file.
   Use a fake only at a boundary that we do not own or cannot run, for example the clock.
4. Do not mock our own code.
5. Make each test deterministic. The tests run with `-race -shuffle=on`, so a test must not depend
   on the order of tests or on data from another test. Do not use `sleep` to wait for an event.
6. Name the test after the behavior, for example `TestErrorCacheKeepsExistingCacheControl`.
7. Build the test data with small helpers that set only the fields that the test is about.

## What not to test

- Accessors, constructors, plain data types and mapping code without logic.
- Behavior of `net/http` itself.
- Configuration values and constants.

## References

- Kent Beck, "Test Desiderata": https://testdesiderata.com/
- Software Engineering at Google, chapter 12 "Unit Testing" (test behaviors through public APIs):
  https://abseil.io/resources/swe-book/html/ch12.html
- Software Engineering at Google, chapter 13 "Test Doubles" (prefer real implementations):
  https://abseil.io/resources/swe-book/html/ch13.html
