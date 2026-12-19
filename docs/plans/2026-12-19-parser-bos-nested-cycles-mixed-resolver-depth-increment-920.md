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
- [ ] Archive plan before implementation.
- [ ] Add one table/subtest-driven Parse-level test to existing `parser/parser_test.go`.
- [ ] Assert nested mutual cycle closes finitely in each root.
- [ ] Assert Type 3 hit becomes executable canonical Name.
- [ ] Assert Type 6 miss preserves encoded index and immediate-name semantics.
- [ ] Assert resolver order on success is repeated per root.
- [ ] Assert exact depth 7 succeeds and depth 6 fails before Resolver callbacks.
- [ ] Assert failed Parse returns nil Program and leaves parser at pos 0/depth 0.
- [ ] No extra test file and no production changes unless a defect is exposed.
- [ ] Record CI/runtime validation honestly; CI failure does not block the next increment.

## Validation
- Run gofmt, focused Parser tests, `go test ./...`, race, vet, and coverage when a Go runtime is available.
- If unavailable, record tests as unexecuted; do not claim passing results.
