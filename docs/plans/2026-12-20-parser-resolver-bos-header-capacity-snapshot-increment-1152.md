# Increment 1152 — Resolver mutation of BOS headers and capacity-tail records

- **Branch:** `main`
- **Status:** regression committed; formatting, execution, and CI verification pending.
- **Context:** Existing Resolver regressions mainly mutate caller-owned object records and nested payload backing. This increment isolates a separate snapshot boundary: the Resolver mutates a caller-owned BOS node's scalar metadata and slice header itself, as well as both visible and capacity-only table records, after Parser construction. The parser snapshot must retain the pre-callback node header and complete object-table capacity.
- [x] Add `TestParserResolverMutationOfCallerBOSHeaderAndCapacityTailDoesNotChangeSnapshot` to the existing `parser/parser_test.go`; no new test file.
- [x] Construct an outer BOS containing an encoded system name and a separate nested BOS whose object table has a visible record plus a capacity-only record.
- [x] In the Resolver callback, mutate the caller-owned nested BOS metadata (`TokenType`, `Tag`, `TopLevelCount`, `Executable`, `TotalSize`), nil its `Objects` slice header, and overwrite both visible and capacity-only source records.
- [x] Assert the Parser snapshot retains the original scalar metadata, slice len/cap, visible value, and capacity-tail value before and after Parse.
- [x] Assert the caller-owned BOS and backing records reflect all intended mutations, proving the callback actually ran against source objects.
- [x] Verify Parse materializes the original snapshotted visible value, Resolver result, and cached Parse behavior.
- [x] Update development plan, status, and log incrementally.
- [ ] Run gofmt, focused Parser tests, `go test ./...`, and inspect Go CI / Runner Diagnostic results. Execution evidence pending; queued or cancelled jobs are not passes.
- **Test organization:** Parser tests remain grouped in `parser/parser_test.go`.
- **Production scope:** no production changes unless a reproducible defect is found.

- Test commit: `43ca91803ebd9f82f7159c43d68d8b4e2dc99c5b`.

- CI snapshot for Increment 1152 test commit `43ca91803ebd9f82f7159c43d68d8b4e2dc99c5b`: Go CI run `50540813929` is pending with no jobs allocated; Runner Diagnostic run `50540813928` is queued with job `155948022982` not started. Combined commit status reports no checks. Increment 1151 Go CI run `50540528598` has completed as cancelled; its Runner Diagnostic run `50540528627` remains queued with job `155947132818` not started. No gofmt or Go test execution evidence is available; validation remains pending.
