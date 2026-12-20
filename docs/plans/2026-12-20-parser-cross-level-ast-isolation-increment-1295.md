# Increment 1295 — Cross-level AST node storage isolation

- Date: 2026-12-20
- Branch: main
- Workstream: PS-001 — Parser AST materialization
- Status: regression updated; execution and CI verification pending

## Context
Go CI #3451 (run 50576573675) remains queued. Increment 1294 checks overlapping child slots under corresponding parent nodes. That does not detect a pathological cross-depth alias where a node slot in one tree level overlaps a node slot at another level in the other root.

## Tasks
- [x] Inspect CI #3451 status and preserve its queued state accurately.
- [x] Review the shared/cyclic BOS roots regression.
- [x] Traverse every Node slot in each expanded root and reject any cross-root pointer alias, independent of depth.
- [x] Keep all tests in parser/parser_test.go.
- [ ] Run gofmt and focused Parser tests.
- [ ] Run full tests, race, vet, fuzz, and coverage.
- [ ] Verify CI and fix confirmed failures.

## Acceptance criteria
- No Node slot in root 0 aliases any Node slot in root 1, including cross-depth/shifted-slice aliases.
- Existing recursive shape, per-parent slice overlap, and atom-value mutation checks remain.
- Tests stay grouped in parser/parser_test.go.
- No validation pass is claimed without execution evidence.
