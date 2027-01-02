# Increment 919 — BOS multiple cycles and unresolved resolver names

Date: 2026-12-19
Branch: main
Module: parser

## Goal
Exercise multiple independent cycles inside a shared BOS subgraph while the system-name resolver misses both ordinary and immediately-evaluated names.

## Scope
- Add one Parse-level integration test to the existing `parser/parser_test.go`.
- Two top-level roots share one subgraph containing two distinct self-referential arrays.
- Include a Type 3 encoded literal name and a Type 6 encoded immediately-evaluated name in the shared subgraph.
- Configure the resolver to return `("", false)` for each lookup.
- Assert both roots independently materialize both finite cycle closures.
- Assert unresolved encoded payloads, indices, literal attributes, token kinds, and executable attributes remain unchanged.
- Assert resolver call order is repeated for each materialized root and parser state commits on success.
- No production change unless the integration test exposes a defect; do not add another test file.

## Acceptance
- [x] Plan archived before implementation.
- [x] Parse-level test asserts success for two roots sharing a subgraph with two independent self-cycles.
- [x] Each root is asserted to have two finite cycle closures and both unresolved encoded-name atoms.
- [x] Resolver call order is asserted as [101, 102, 101, 102].
- [x] Type 3 literal attribute and Type 6 immediate-name semantics are asserted after resolver misses.
- [x] Parser state is asserted at pos 2, depth 0.
- [x] Test remains in `parser/parser_test.go`; no additional test file.
- [x] Go CI run #2809 and Runner Diagnostic run #2423 failed; both jobs reported `steps=null` and no logs URL. Root cause is unknown; CI failure does not block progress.
- [x] Local Go runtime validation remains unavailable; no test pass or coverage result is claimed.

## Validation
- Run gofmt, focused Parser test, `go test ./...`, race, vet, and coverage when a Go runtime is available.
- If unavailable, state that execution was not performed; never infer a pass.
