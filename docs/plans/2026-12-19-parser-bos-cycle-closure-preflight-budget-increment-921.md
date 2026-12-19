# Increment 921 — BOS cycle-closure expansion budget preflight

Date: 2026-12-19
Branch: main
Module: parser

## Goal
Verify that cycle-closing array nodes and resolver-backed leaves are included in the shared, all-roots BOS preflight materialization budget, and that budget exhaustion prevents all Resolver callbacks and partial Program publication.

## Design
- Build two top-level roots that independently expand the same compact binary DAG shape.
- Each DAG level branches twice to the same next-level array, producing repeated materialization paths.
- Each terminal array contains a self-reference (a cycle-closing array node) and an encoded Type 3 name.
- Use 17 branching levels so the first root stays below the global limit while the second root pushes the aggregate preflight count over `maxBinaryMaterializedNodes`.
- The Resolver records calls and would resolve the terminal name if materialization were reached.

## Acceptance
- [x] Archive plan before implementation.
- [x] Added a Parse-level regression test to existing `parser/parser_test.go`.
- [x] Asserted aggregate preflight fails with `binary object materialization node limit exceeded`.
- [x] Asserted no Resolver callback occurs because every root must pass preflight before materialization.
- [x] Asserted Parse returns nil Program and parser position/depth remain 0.
- [x] Asserted repeated Parse returns the cached error without invoking Resolver.
- [x] Test remains in the existing Parser module test file; no production changes or extra test files.
- [x] Go CI run #2812 and Runner Diagnostic run #2426 failed; their jobs returned `steps=null` and no logs URL, so root cause is unknown. CI failure does not block next work.
- [ ] Local gofmt, focused Parser tests, `go test ./...`, race, vet, and coverage remain unexecuted; no pass or coverage percentage is claimed.

## Validation
- Run gofmt, focused Parser tests, `go test ./...`, race, vet, and coverage when a Go runtime is available.
- If unavailable, record tests as unexecuted; do not claim passing results.
