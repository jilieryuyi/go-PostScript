# Increment 917 — BOS cycle-closure depth boundary and rollback

Date: 2026-12-19
Branch: main
Module: parser

## Goal
Specify and regression-test the maximum-depth boundary for a BOS array reference that closes a cycle, including cleanup of the active recursion path when the boundary is exceeded.

## Scope
- Add focused subtests to the existing `parser/parser_test.go`.
- Construct a two-array cycle: root array -> child array -> cycle-closing root reference.
- At maxDepth 3, assert the cycle-closing node is materialized as a finite empty-child array and the shared materialization counter reaches exactly three.
- At maxDepth 2, assert the cycle-closing reference is rejected with the nesting-depth SyntaxError, the counter reflects the attempted third node, and deferred path cleanup empties the path map.
- Keep all Parser tests grouped; do not create another test file.
- No production change unless the regression exposes a mismatch with the intended depth semantics.

## Acceptance
- [x] Plan archived before implementation.
- [x] Exact depth boundary succeeds and materializes the cycle closure (regression assertions added).
- [x] One level beyond the boundary fails with the exact depth error (regression assertions added).
- [x] The recursion path is asserted empty after both success and failure.
- [x] Shared node counter is asserted exactly three in both cases (the cycle-closing node is charged before depth validation).
- [x] Test stays in `parser/parser_test.go`; no additional test file.
- [x] Push workflow lookup for test commit returned no runs. Local runtime validation remains unavailable; no pass is claimed.

## Validation
- Run gofmt, focused Parser test, `go test ./...`, race, vet, and coverage when a Go runtime is available.
- If local Go execution is unavailable, record that as unavailable, not as a test failure or pass.
- Inspect workflow jobs/logs and do not infer a source failure from empty job metadata.
