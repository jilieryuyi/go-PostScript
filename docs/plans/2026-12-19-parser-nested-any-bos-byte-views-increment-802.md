# Increment 802 — Mixed nested []any/BOS graphs with overlapping byte views

- Branch: `main`
- Focus: exercise the slice-region discovery and clone paths together across a multi-level graph: root `[]any` → BOS object table → nested `[]any` → overlapping `[]byte` views.
- The nested graph also points back to its owning BOS sequence, closing a cross-type cycle.
- Assertions: preserve byte-view offsets, lengths, capacities, shared backing identity, and contents; preserve the BOS back-reference; detach all mutable storage from caller-owned bytes and nested slices; independent clone calls remain isolated.
- Test organization: add one focused test to existing `parser/parser_test.go`; no new test file.
- Avoid duplicating standalone byte-slice and BOS alias tests; this increment covers their combined multi-level topology.
- Production changes only if a concrete defect is exposed.
- Validation: gofmt, focused test, `go test ./parser`, `go test ./...`, race, vet. Do not mark unexecuted checks passed.
- CI failures do not block development.

## Checklist

- [x] Archive plan before implementation.
- [ ] Add nested mixed-graph regression to existing parser test file.
- [ ] Verify overlapping byte views and cross-type cycle through both graph paths.
- [ ] Run formatting and Go validation when a runnable source checkout is available.
- [ ] Record CI outcome and update plan/status.
- [ ] Mark implementation complete separately from runtime validation.
