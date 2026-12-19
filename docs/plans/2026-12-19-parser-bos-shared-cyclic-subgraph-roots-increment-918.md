# Increment 918 — BOS shared cyclic subgraph across Parse roots

Date: 2026-12-19
Branch: main
Module: parser

## Goal
Add Parse-level integration coverage for multiple top-level BOS roots that share one cyclic array subgraph and contain a resolver-backed system name.

## Scope
- Add one focused test to the existing `parser/parser_test.go`.
- Build two top-level array roots that both reference the same shared array.
- The shared array contains a self-referential array and an encoded system-name atom.
- Assert Parse materializes independent finite AST copies for both roots, including each cycle-closing node.
- Assert the shared encoded name is resolved once per materialized root (two resolver calls total), demonstrating preflight does not invoke callbacks and path state does not leak between roots.
- Assert parser position/depth state is committed only after successful parsing.
- No production change unless the integration test exposes a defect; do not add another test file.

## Acceptance
- [x] Plan archived before implementation.
- [x] Parse-level test asserts success with two top-level roots sharing the same cyclic subgraph.
- [x] Each root is asserted to contain the shared-subgraph shape and a finite cycle closure.
- [x] Resolver call count is asserted to be exactly twice, once per materialized copy.
- [x] Both resolved atom values and executable-name token kinds are asserted in the AST.
- [x] Parser state is asserted at pos 2, depth 0.
- [x] Test remains in `parser/parser_test.go`; no additional test file.
- [x] Runner Diagnostic run #2422 failed; its only job reported `steps=null` and no logs URL, so the root cause is unknown. CI failure does not block development.
- [x] Local Go runtime validation remains unavailable; no pass is claimed.

## Validation
- Run gofmt, focused Parser test, `go test ./...`, race, vet, and coverage when a Go runtime is available.
- If unavailable, state that execution was not performed; never infer a pass.
