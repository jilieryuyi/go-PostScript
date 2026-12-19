# Increment 1152 — Resolver mutation of BOS headers and capacity-tail records

- **Branch:** `main`
- **Status:** planned; implementation and validation pending.
- **Context:** Existing Resolver regressions mainly mutate caller-owned object records and nested payload backing. This increment isolates a separate snapshot boundary: the Resolver mutates a caller-owned BOS node's scalar metadata and slice header itself, as well as both visible and capacity-only table records, after Parser construction. The parser snapshot must retain the pre-callback node header and complete object-table capacity.
- [ ] Add one focused regression to the existing `parser/parser_test.go`; do not create another test file.
- [ ] Construct an outer BOS containing an encoded system name and a separate nested BOS whose object table has a visible record plus a capacity-only record.
- [ ] In the Resolver callback, mutate the caller-owned nested BOS metadata (`TokenType`, `Tag`, `TopLevelCount`, `Executable`, `TotalSize`), replace its `Objects` slice header, and overwrite both visible and capacity-only source records.
- [ ] Assert the Parser snapshot retains the original scalar metadata, slice len/cap, visible value, and capacity-tail value before and after Parse.
- [ ] Assert the caller-owned BOS and backing records reflect all intended mutations, proving the callback actually ran against source objects.
- [ ] Verify Parse materializes the original snapshotted visible value, Resolver result, and cached Parse behavior.
- [ ] Update development plan, status, and log incrementally.
- [ ] Run gofmt, focused Parser tests, `go test ./...`, and inspect Go CI / Runner Diagnostic results. Queued or cancelled jobs are not passes.
- **Test organization:** Parser tests remain grouped in `parser/parser_test.go`.
- **Production scope:** no production changes unless a reproducible defect is found.
