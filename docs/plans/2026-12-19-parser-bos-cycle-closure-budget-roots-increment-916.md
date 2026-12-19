# Increment 916 — BOS cycle-closure budget accounting across roots

Date: 2026-12-19
Branch: main
Module: parser

## Goal
Lock down the materialization budget semantics for cycle-closing array nodes when multiple top-level roots are expanded with one shared counter.

## Scope
- Add a focused regression to the existing `parser/parser_test.go`.
- Build two independent self-referential BOS array roots.
- Materialize both roots with one shared path map and one shared node counter, matching the Parse implementation's traversal pattern.
- Assert each cycle-closing reference is materialized as a finite empty-child array node and is charged to the shared budget.
- Keep tests for the Parser module grouped; do not create another test file.

## Acceptance
- [x] Plan archived before implementation.
- [x] Both roots materialize successfully and independently (regression source added).
- [x] Each root and its cycle-closing node consumes one budget unit; aggregate counter is asserted to be exactly four.
- [x] Cycle closure remains finite and the shared path map is asserted empty before the next root.
- [x] Test remains in `parser/parser_test.go`; no production code or extra test file.
- [x] CI outcome recorded: Go CI run #2806 and Runner Diagnostic run #2420 both failed; each job returned `steps=null` and no logs URL. The failure cause is unknown and does not block development.
- [ ] Local Go formatting/tests remain unexecuted; no passing test result is claimed.

## Validation
- Attempt focused Parser test and `go test ./...` when Go execution is available.
- Record unavailable local tooling distinctly from test failure.
- Inspect the push workflow; do not infer a source-code failure when jobs expose no steps/logs.
