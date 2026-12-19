# Increment 795 — BOS mixed-cycle clone invariance under token-root permutations

- [x] Inspect existing graph snapshot tests; forward/reverse root-order coverage exists but does not exercise the full permutation space.
- [x] Select bounded gap: permute five token roots in a cyclic graph spanning three BOS nodes and shared `[]any` regions, then assert identical alias topology.
- [ ] Archive plan and update roadmap/status before implementation.
- [ ] Add bounded fuzz target beside existing BOS graph snapshot tests in `parser/parser_test.go`; no new test file.
- [ ] Generate deterministic root permutations from bounded fuzz bytes.
- [ ] Assert all sequence and slice edges close on the correct cloned nodes regardless of discovery order.
- [ ] Verify each permutation detaches source graph and that mutation through one clone edge is visible only through aliases in that Parser snapshot.
- [ ] Include an additional Parser constructed from the same source graph to verify cross-instance isolation.
- [ ] Run gofmt, focused fuzz seeds, `go test ./parser`, `go test ./...`, race, and vet when available; never mark unexecuted checks passed.
- [ ] Record CI result; CI failures do not block development.
- [ ] Mark implementation and validation separately in plan and status.

## Test organization
Append the fuzz target to `parser/parser_test.go` next to `TestNewTokenRootOrderDoesNotChangeCloneGraph`. No new test file.

## Scope
Test-only increment unless a reproducible production defect is exposed.