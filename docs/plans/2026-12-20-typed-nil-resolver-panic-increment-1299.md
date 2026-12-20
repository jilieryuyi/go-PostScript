# Increment 1299 — Typed-nil Resolver panic containment

- Date: 2026-12-20
- Branch: main
- Workstream: PS-002 — Resolver and BOS failure boundaries
- Status: regression coverage committed; execution/CI verification pending

## Evidence
- CI #3458 (run 50577177725) remained queued at inspection; it is not a test result.
- Existing coverage verifies explicit panic(nil), ordinary Resolver panic, cache identity, failure rollback, and ASCII/BOS resolver paths.
- A distinct edge case remained: an interface containing a nil `lexer.SystemNameResolverFunc` is non-nil, so the Parser enters the configured-resolver path and invoking the nil function panics. This must be contained identically for ASCII and BOS encoded names.

## Tasks
- [x] Re-check CI #3458; queued, no execution result.
- [x] Add a table-driven regression for typed-nil resolver values on ASCII and BOS paths.
- [x] Verify the panic becomes ResolverPanicError, no Program is published, the error is cached, and parser position/depth remain at the failure boundary.
- [x] Keep Resolver regression in parser/parser_test.go with related Parser tests.
- [ ] Run gofmt and focused Parser tests.
- [ ] Run full tests, race, vet, fuzz, and coverage.
- [ ] Confirm final CI and repair demonstrated failures.

## Acceptance criteria
- Typed-nil resolver interfaces do not escape as panics.
- Both ASCII and BOS paths return cached ResolverPanicError and no partial Program.
- No local test pass is claimed without execution evidence.
