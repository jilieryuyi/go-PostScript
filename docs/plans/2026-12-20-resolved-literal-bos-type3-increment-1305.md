# Increment 1305 — Resolved literal BOS Type 3 source semantics

- Date: 2026-12-20
- Branch: main
- Workstream: PS-002 — Resolver and BOS name semantics
- Status: implementation committed; validation pending

## Scope
Close a focused source-API attribute gap: a resolved literal Type 3 BOS name must remain literal after Resolver substitution.

## Tasks
- [x] Extend the existing mixed Resolver outcomes test with a resolved literal Type 3 record.
- [x] Assert the canonical name value and LiteralName token kind.
- [x] Assert the AST node remains non-executable.
- [x] Preserve callback source order across mixed hit/miss Type 3 and Type 6 records.
- [x] Keep tests grouped in parser/parser_test.go.
- [ ] Run gofmt and focused Parser tests.
- [ ] Run full tests, race, vet, fuzz, and lexer/parser coverage.
- [ ] Confirm GitHub Actions execution and repair demonstrated failures.

## Validation honesty
No local Go execution is available through the GitHub connector. Tests remain unverified until CI reports execution.

## Acceptance criteria
- Resolver hit for literal Type 3 record becomes a LiteralName.
- The canonical resolved name is preserved.
- The node remains non-executable.
- Resolver calls follow the exact source record order.
