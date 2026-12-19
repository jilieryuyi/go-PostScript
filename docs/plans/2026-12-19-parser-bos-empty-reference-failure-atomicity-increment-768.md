# Increment 768 — BOS empty-reference parse failure atomicity fuzzing

- [x] Extend the existing `parser/parser_test.go` fuzz coverage; do not create a separate test file.
- [x] Generate a BOS object table containing multiple zero-length array references, with valid offsets at the beginning/interior/exact end and one selected invalid offset (negative or beyond end).
- [x] Vary the failing root position and place optional valid scalar tokens before the BOS token to exercise non-zero parser cursors.
- [x] Assert `Parse` returns a nil Program and the expected `SyntaxError` at the BOS token source position.
- [x] Assert the BOS token cursor is not advanced on partial materialization failure, composite depth is restored, and repeated `Parse` calls return the same cached error.
- [x] Preserve all existing empty-reference metadata and path-isolation coverage; no production change unless a defect is exposed.
- [ ] Run gofmt, focused fuzz seeds/fuzzing, `go test ./parser`, `go test ./...`, race, and vet when a runnable environment is available; never report unexecuted checks as passed.
- [ ] Record Actions outcomes separately. CI failures do not block the next implementation increment.

## Completion

- Status: implemented; runtime verification pending.
- Branch: `main`.
- Runtime verification: pending; no local Go execution was available in this workflow.
