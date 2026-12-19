# Increment 767 — BOS empty-reference boundary fuzzing

- [ ] Add a bounded fuzz target in `parser/parser_test.go` generating multiple zero-length array references across object-table boundaries.
- [ ] Vary object-table size and valid offsets from zero through the exact one-past-end boundary; preserve each reference's zero length metadata.
- [ ] Assert every reference materializes as an empty ArrayNode with exact offset metadata, source span, executable attribute, and independent node identity.
- [ ] For each generated table, derive invalid negative and beyond-end offsets and assert `binaryObjectNode` returns the expected SyntaxError without mutating caller path state.
- [ ] Assert top-level BOS child count/order, EOF exclusion, final parser cursor, and depth restoration.
- [ ] Keep all coverage in `parser/parser_test.go`; no new test file or production change unless a defect is found.
- [ ] Run gofmt, fuzz seeds/focused fuzz, `go test ./parser`, `go test ./...`, race, and vet when possible; do not mark unexecuted checks as passed.
- [ ] Record CI results separately; CI failures do not block progress.

## Completion
- Status: planned.
- Runtime verification: pending.
- Branch: `main`.
