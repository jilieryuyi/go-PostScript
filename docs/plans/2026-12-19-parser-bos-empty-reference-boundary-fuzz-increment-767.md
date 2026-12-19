# Increment 767 — BOS empty-reference boundary fuzzing

- [x] Add a bounded fuzz target in `parser/parser_test.go` generating multiple zero-length array references across object-table boundaries.
- [x] Vary object-table size and valid offsets from zero through the exact one-past-end boundary; preserve each reference's zero length metadata.
- [x] Assert every reference materializes as an empty ArrayNode with exact offset metadata, source span, executable attribute, and independent node identity.
- [x] For each generated table, derive invalid negative and beyond-end offsets and assert `binaryObjectNode` returns the expected SyntaxError without mutating caller path state.
- [x] Assert top-level BOS child count/order, EOF exclusion, final parser cursor, and depth restoration.
- [ ] Keep all coverage in `parser/parser_test.go`; no new test file or production change unless a defect is found.
- [ ] Run gofmt, fuzz seeds/focused fuzz, `go test ./parser`, `go test ./...`, race, and vet when possible; do not mark unexecuted checks as passed.
- [ ] Record CI results separately; CI failures do not block progress.

## Completion
- Status: fuzz target implemented; runtime verification pending.
- Runtime verification: pending.
- Branch: `main`.

- Implementation commit: `a67a3daa43715eba4d70798217f05d5627b7b56e`.
- Runtime verification: pending; no test pass claimed.

- CI result: Go CI #2595 and Runner Diagnostic #2209 failed; both jobs returned `steps=null` and `logs_url=null`, so no actionable diagnostic was exposed. CI failure does not block development.
