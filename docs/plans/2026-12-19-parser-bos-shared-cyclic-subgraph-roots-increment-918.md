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
- [ ] Plan archived before implementation.
- [ ] Parse succeeds with two top-level roots sharing the same cyclic subgraph.
- [ ] Each root contains the expected shared-subgraph shape and a finite cycle closure.
- [ ] Resolver is called exactly twice, once per materialized copy.
- [ ] Both resolved atom values are present in the AST.
- [ ] Parser state ends at pos 2, depth 0.
- [ ] Test remains in `parser/parser_test.go`.
- [ ] Record CI and runtime validation honestly; CI failure does not block progress.

## Validation
- Run gofmt, focused Parser test, `go test ./...`, race, vet, and coverage when a Go runtime is available.
- If unavailable, state that execution was not performed; never infer a pass.
