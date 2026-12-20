# Increment 1299 — Typed-nil Resolver nil-function miss semantics

- Date: 2026-12-20
- Branch: main
- Workstream: PS-002 — Resolver and BOS failure boundaries
- Status: regression test corrected; execution/CI verification pending

## Evidence
- CI #3458 (run 50577177725) remained queued at inspection; it is not a test result.
- Existing coverage verifies explicit panic(nil), ordinary Resolver panic, cache identity, failure rollback, and ASCII/BOS resolver paths.
- An interface containing a nil lexer.SystemNameResolverFunc is non-nil, but its ResolveSystemName method explicitly checks the nil function and returns a miss. The previous increment incorrectly expected a panic; that assertion was invalid.

## Tasks
- [x] Re-check CI #3458; queued, no execution result.
- [x] Correct the table-driven regression to assert unresolved encoded-name preservation for ASCII and BOS paths.
- [x] Verify no panic occurs, encoded payloads remain intact, the successful Program is cached, and parser state reaches normal completion.
- [x] Keep Resolver regression in parser/parser_test.go with related Parser tests.
- [ ] Run gofmt and focused Parser tests.
- [ ] Run full tests, race, vet, fuzz, and coverage.
- [ ] Confirm final CI and repair demonstrated failures.

## Acceptance criteria
- Typed-nil SystemNameResolverFunc interfaces preserve unresolved encoded names on both ASCII and BOS paths.
- Successful Parse returns and caches the same Program.
- No local test pass is claimed without execution evidence.
