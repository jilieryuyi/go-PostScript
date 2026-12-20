# Increment 1292 — Deep isolation for shared cyclic BOS roots

- Date: 2026-12-20
- Branch: main
- Workstream: PS-001 — Lexer and structural parser
- Status: implementation/test source updated; execution and CI verification pending

## Goal
Strengthen the regression guarantee that two top-level tokens referencing the same cyclic Binary Object Sequence graph produce independent AST expansions.

## Tasks
- [x] Inspect the existing shared cyclic BOS root regression.
- [x] Extend the existing test to mutate each resolved-name leaf in the first root.
- [x] Verify the corresponding leaf in the second root remains unchanged and does not share leaf storage.
- [x] Keep all coverage in parser/parser_test.go; do not create another Parser test file.
- [ ] Run gofmt and focused Parser tests.
- [ ] Run go test ./..., race, vet, fuzz, and coverage gates.
- [ ] Inspect CI for the final commit and fix confirmed failures.

## Acceptance criteria
- Every corresponding name leaf is independently addressable across root expansions.
- Mutating any tested leaf under root 0 does not change root 1.
- Existing resolver traversal order, finite cycle closure, source spans, and parser final state assertions remain intact.
- No test-file proliferation.
- Do not mark validation complete without actual test/CI evidence.

## Result
Test source has been strengthened. Runtime validation remains pending; no passing test result or coverage percentage is claimed.
