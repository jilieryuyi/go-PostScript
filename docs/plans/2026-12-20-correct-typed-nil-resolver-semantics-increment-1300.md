# Increment 1300 — Correct typed-nil Resolver semantics

- Date: 2026-12-20
- Branch: main
- Workstream: PS-002 — Resolver and BOS failure boundaries
- Status: corrected regression test committed; CI pending

## Finding
The previous increment incorrectly treated a typed-nil lexer.SystemNameResolverFunc as a panic source. Inspection of lexer/lexer.go shows its ResolveSystemName method explicitly checks f == nil and returns (empty name, false). The interface itself is non-nil, but invoking the method is a normal resolver miss, not a panic.

## Tasks
- [x] Re-check CI #3459: still pending/queued; no test result available.
- [x] Correct the previous regression test for ASCII and BOS encoded names.
- [x] Assert original EncodedSystemName payload and executable semantics are preserved.
- [x] Assert successful Program pointer is cached and parser state completes normally.
- [x] Keep the test in parser/parser_test.go; no new test file.
- [ ] Run gofmt and focused Parser tests.
- [ ] Run full tests, race, vet, fuzz, and coverage.
- [ ] Confirm final CI and repair any demonstrated failures.

## Acceptance criteria
- A typed-nil SystemNameResolverFunc is a resolver miss, not a panic.
- ASCII and BOS encoded-name values remain unresolved and unchanged.
- Repeated Parse returns the cached Program.
- No test pass is claimed without execution evidence.
