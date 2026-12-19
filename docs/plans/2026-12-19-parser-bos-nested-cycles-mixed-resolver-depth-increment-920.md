# Increment 920 — BOS nested shared cycles, depth paths, and mixed resolver outcomes

Date: 2026-12-19
Branch: main
Module: parser

## Goal
Combine nested mutual-cycle materialization, two roots reaching a shared graph at different depths, and mixed system-name resolver hit/miss behavior in one Parse-level regression test.

## Design
- Two top-level BOS roots reach the same shared array; the second root adds one wrapper level.
- The shared array contains a nested A -> B -> A mutual cycle, a Type 3 encoded executable name, and a Type 6 encoded immediate-name reference.
- Resolver returns a canonical name for Type 3 (hit) and a miss for Type 6.
- At maxDepth 7, both roots must parse and each materialization must independently invoke the resolver in depth-first order.
- At maxDepth 6, the shallower root is within the cycle-closure boundary but the later deeper root exceeds it; preflight must reject before any Resolver callback and return no Program.

## Acceptance
- [x] Archive plan before implementation.
- [x] Added one subtest-driven Parse-level test to existing `parser/parser_test.go`.
- [x] Asserted nested mutual cycle closes finitely in each root.
- [x] Asserted Type 3 hit becomes executable canonical Name.
- [x] Asserted Type 6 miss preserves encoded index and immediate-name semantics.
- [x] Asserted resolver order on success is repeated per root (`[201, 202, 201, 202]`).
- [x] Asserted exact depth 7 succeeds and depth 6 fails before Resolver callbacks.
- [x] Asserted failed Parse returns nil Program, caches the error, and leaves parser at pos 0/depth 0.
- [x] Test is in existing `parser/parser_test.go`; no extra test file or production changes.
- [x] At workflow lookup, no push workflow runs were associated with test commit `eb5ba17c1945e471c72203be643c643a450d82ce`; no CI result is available yet. CI does not block progress.
- [ ] Local gofmt, focused Parser tests, `go test ./...`, race, vet, and coverage remain unexecuted; no pass or coverage percentage is claimed.

## Validation
- Run gofmt, focused Parser tests, `go test ./...`, race, vet, and coverage when a Go runtime is available.
- If unavailable, record tests as unexecuted; do not claim passing results.
