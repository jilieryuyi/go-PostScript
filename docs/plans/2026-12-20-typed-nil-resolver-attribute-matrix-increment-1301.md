# Increment 1301 — Typed-nil Resolver attribute matrix

- Date: 2026-12-20
- Branch: main
- Workstream: PS-002 — Resolver and BOS failure boundaries
- Status: regression matrix committed; CI pending

## Scope
Extend increment 1300's corrected typed-nil SystemNameResolverFunc regression beyond the executable Type 3 case. Cover ordinary ASCII executable/literal names, BOS Type 3 executable/literal names, and BOS Type 6 immediately-evaluated names. Preserve original encoded index and each format's executable semantics.

## Tasks
- [x] Re-audit parser resolver entry paths: ASCII resolver applies to EncodedName; BOS Type 3/6 resolution occurs during materialization.
- [x] Expand the existing single Parser test in parser/parser_test.go to five table cases; no new test file.
- [x] Correct the stale test comment left by increment 1299.
- [x] Assert token kind, encoded index, executable flag, cached Program identity, and final parser state.
- [ ] Run gofmt and focused Parser tests.
- [ ] Run full tests, race, vet, fuzz, and coverage.
- [ ] Confirm CI and repair any demonstrated failures.

## Validation honesty
GitHub connector operations can inspect and commit source, but do not execute Go tests locally. No test pass is claimed until CI or an execution-capable environment reports it.

## Acceptance criteria
- Typed-nil SystemNameResolverFunc is a normal miss on every applicable path.
- Literal Type 3 names remain non-executable; Type 6 remains immediately evaluated and non-executable.
- EncodedSystemName payload and index remain unchanged on miss.
- Parse result caching and Parser completion state remain stable.
