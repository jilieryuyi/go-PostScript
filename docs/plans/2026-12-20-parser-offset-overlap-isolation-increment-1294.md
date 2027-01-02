# Increment 1294 — Detect offset-overlapping AST child slices

- Date: 2026-12-20
- Branch: main
- Workstream: PS-001 — Lexer and structural parser
- Status: test source updated; execution and CI verification pending

## Context
CI #3450 (run 50576460608) is still pending with its test job queued. No test outcome is available. Review of increment 1293 found that comparing only equal child indices does not detect two slices that share backing storage while beginning at different offsets.

## Tasks
- [x] Inspect CI #3450 status; preserve the pending status accurately.
- [x] Review the recursive AST isolation helper.
- [x] Compare every left child slot with every right child slot at each corresponding parent to detect offset-overlapping storage.
- [x] Keep the regression in parser/parser_test.go.
- [ ] Run gofmt and focused Parser tests.
- [ ] Run full tests, race, vet, fuzz, and coverage.
- [ ] Verify CI for the final commit and fix confirmed failures.

## Acceptance criteria
- Any shared Node slot between the corresponding child slices is detected, including shifted/partial overlap.
- Corresponding AST shape and atom values remain validated.
- The test remains grouped in parser/parser_test.go.
- No test or coverage pass is claimed without execution evidence.
