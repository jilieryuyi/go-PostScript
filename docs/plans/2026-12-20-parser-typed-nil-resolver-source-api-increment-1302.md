# Increment 1302 — Typed-nil Resolver source API integration

- Date: 2026-12-20
- Branch: main
- Workstream: PS-002 — Resolver and BOS failure boundaries
- Status: implementation committed; validation pending

## Scope
Extend the typed-nil resolver contract test from direct Parser construction to the public source parsing API. Exercise one BOS source containing both an ordinary executable Type 3 name and an immediately-evaluated Type 6 name.

## Tasks
- [x] Review existing direct-Parser typed-nil matrix and source-level resolver-miss coverage.
- [x] Add a source-entrypoint regression using a typed-nil SystemNameResolver interface.
- [x] Assert encoded indices, token kinds, and executable semantics remain unchanged.
- [x] Keep the regression in parser/parser_test.go; do not add a separate test file.
- [ ] Run gofmt and focused Parser tests.
- [ ] Run full tests, race, vet, fuzz, and parser/lexer coverage.
- [ ] Confirm GitHub Actions execution and repair demonstrated failures.

## Validation honesty
The GitHub connector can commit and inspect repository source but cannot execute Go commands locally. No test or coverage pass is claimed until CI reports an executed result.

## Acceptance criteria
- A typed-nil resolver interface is accepted by ParseSourceWithSystemNameResolver without panic.
- BOS Type 3 remains an executable EncodedName with its original index.
- BOS Type 6 remains a non-executable ImmediatelyEvaluatedName with its original index.
- All regression cases remain grouped in parser/parser_test.go.
