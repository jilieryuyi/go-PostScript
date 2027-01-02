# Increment 795 — BOS mixed-cycle clone invariance under token-root permutations

- [x] Inspect existing graph snapshot tests; forward/reverse root-order coverage exists but does not exercise the full permutation space.
- [x] Select bounded gap: permute five token roots in a cyclic graph spanning three BOS nodes and shared `[]any` regions, then assert identical alias topology.
- [ ] Archive plan and update roadmap/status before implementation.
- [x] Add bounded fuzz target beside existing BOS graph snapshot tests in `parser/parser_test.go`; no new test file.
- [x] Generate deterministic root permutations from bounded fuzz bytes.
- [x] Assert all sequence and slice edges close on the correct cloned nodes regardless of discovery order.
- [x] Verify each permutation detaches source graph and that mutation through one clone edge is visible only through aliases in that Parser snapshot.
- [x] Include an additional Parser constructed from the same source graph to verify cross-instance isolation.
- [ ] Run gofmt, focused fuzz seeds, `go test ./parser`, `go test ./...`, race, and vet when available; never mark unexecuted checks passed.
- [x] Record CI result; CI failures do not block development.
- [x] Mark implementation complete and validation pending separately separately in plan and status.

## Test organization
Append the fuzz target to `parser/parser_test.go` next to `TestNewTokenRootOrderDoesNotChangeCloneGraph`. No new test file.

## Scope
Test-only increment unless a reproducible production defect is exposed.
## Implementation outcome
- Added `FuzzParserBOSGraphCloneRootPermutationInvariance` to existing `parser/parser_test.go`; no new test file.
- Generates bounded deterministic permutations of five token roots spanning three cyclic BOS nodes and shared `[]any` regions.
- Verifies sequence identities, shared-slice aliases, cross-BOS cycle edges, source detachment, mutation propagation inside one snapshot, and isolation from a second Parser.
- No production code changes.
- Runtime validation (gofmt, fuzz execution, parser/full tests, race, vet) remains pending; no pass claimed.
- CI: Go CI and Runner Diagnostic runs completed with failure for implementation commit `3a3390325364ea5e66050681661593692ea7b121`. Both jobs returned empty step lists; log download returned BlobNotFound. Root cause unavailable; CI failure does not block development.
