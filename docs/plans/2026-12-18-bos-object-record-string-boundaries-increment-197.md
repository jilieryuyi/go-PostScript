# Increment 197 — BOS object-record and string-data boundary consistency

## Goal

Lock down the boundary between the contiguous 8-byte object-record region and referenced string/name bytes, including exact-boundary success and malformed offsets.

## Scope

- Add a table-driven regression test to the existing `lexer/lexer_test.go`.
- Cover BOS token types 128–131, respecting each token's byte order.
- Valid case: one String record points to payload offset 8 and one byte of string data follows; verify decoded value and exact BOS end position.
- Invalid case: string offset 4 points into the record itself, causing a partial object-record region.
- Invalid cases: string offset 8 with length 1 at the payload end, and offset 9 beyond the payload; verify bounds errors.
- On decode failures, assert the lexer cursor remains immediately after the BOS header (offset 8), preserving the payload for deterministic recovery.
- No new test file; no production changes unless a defect is demonstrated.

## Checklist

- [x] Add focused object-record/string-data boundary test.
- [ ] Run gofmt and focused test if Go execution is available.
- [ ] Run `go test ./...`; record actual output or environment limitation.
- [x] Update development plan, status, and log.
- [x] Record CI evidence separately; infrastructure failure does not block progress.
- [x] Commit all increment artifacts on `main`.

## Completion criteria

All four BOS variants agree on record/string boundary behavior. A string beginning exactly at the record boundary decodes; offsets overlapping records or exceeding payload bounds fail without advancing the lexer past the header. No test pass is claimed without actual Go command output.


## CI evidence

- Go CI Run `50315961178` (#1748), Job `155206000570`, and Runner Diagnostic Run `50315961252` (#1362), Job `155205997907`, completed as failure with empty step lists.
- No Go command output is available. Formatting and test execution remain unverified; no pass is claimed.
