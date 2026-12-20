# Increment 1293 — Recursive AST storage isolation for shared cyclic BOS roots

- Date: 2026-12-20
- Branch: main
- Workstream: PS-001 — Lexer and structural parser
- Status: test source updated; execution and CI verification pending

## Goal
Prove that separate top-level BOS token roots sharing the same cyclic source graph do not share any expanded AST child storage.

## Tasks
- [x] Re-check CI #3449; the run remains queued and no test job has started.
- [x] Extend the existing regression with recursive corresponding-node and child-slice comparisons.
- [x] Mutate each atom leaf in the first expansion and verify the second expansion remains unchanged.
- [x] Keep all related coverage in parser/parser_test.go.
- [ ] Run gofmt, focused Parser tests, full tests, race, vet, fuzz, and coverage.
- [ ] Verify CI for the final test commit and fix confirmed failures.

## Acceptance criteria
- Corresponding nodes preserve the same tree shape and kinds.
- Corresponding composite child slices have independent backing storage.
- Mutating any atom leaf in root 0 cannot alter root 1.
- Existing resolver call order, cycle closure, source positions, and parser state assertions remain intact.
- No new Parser test file.
- Never mark tests or CI complete without actual evidence.

## Result
The regression source is strengthened recursively. Local execution and CI confirmation remain pending; no passing result or coverage percentage is claimed.
