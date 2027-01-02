# Increment 1303 — Typed-nil pointer Resolver containment

- Date: 2026-12-20
- Branch: main
- Workstream: PS-002 — Resolver and BOS failure boundaries
- Status: implementation committed; validation pending

## Scope
Cover a typed-nil pointer implementation of lexer.SystemNameResolver. Unlike a typed-nil SystemNameResolverFunc, an arbitrary pointer receiver may dereference its nil receiver and panic. Parser must contain that panic as ResolverPanicError.

## Tasks
- [x] Audit the Resolver boundary for interface values containing nil concrete pointers.
- [x] Add a non-function typed-nil pointer implementation to the existing Resolver containment table.
- [x] Verify the existing recovery contract classifies its method panic as ResolverPanicError.
- [x] Keep the regression beside the Resolver contract tests in parser/parser_test.go.
- [ ] Run gofmt and focused Parser tests.
- [ ] Run full tests, race, vet, fuzz, and parser/lexer coverage.
- [ ] Confirm CI execution and repair demonstrated failures.

## Validation honesty
No local Go execution is available through the GitHub repository connector. No tests are marked passed until an actual CI job executes.

## Acceptance criteria
- An interface holding a nil pointer is non-nil and reaches the resolver boundary.
- A panic from its method is recovered and returned as *ResolverPanicError.
- The test remains grouped with the existing resolver contract table.
