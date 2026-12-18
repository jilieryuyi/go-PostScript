# Increment 198 — BOS array-reference boundary consistency

## Goal

Strengthen array-reference boundary regression coverage across all four BOS encodings without duplicating the existing normal-header overlap and basic out-of-range tests.

## Scope

- Add one table-driven test to the existing `lexer/lexer_test.go`.
- Cover BOS token types 128–131 (big/little endian, standard/native-real variants) using extended headers.
- Valid case: an array reference begins at the first record after its own record and ends exactly at the final record in the object-record region.
- Valid shared-target case: two array references point to the same final record; verify both decoded references.
- Invalid case: non-empty array reference has a byte offset not divisible by 8.
- Invalid case: aligned array reference starts at the record-region end and extends one record beyond it.
- For errors, verify the BOS error position and that the lexer cursor remains immediately after the extended header (offset 8), preserving payload.
- No production changes unless tests demonstrate a defect; no new test file.

## Checklist

- [x] Add focused four-encoding array-boundary regression test.
- [ ] Run gofmt and focused test if Go execution is available.
- [ ] Run `go test ./...`; record actual output or environment limitation.
- [x] Update development plan, status, and log.
- [x] Record CI evidence separately; infrastructure failure does not block progress.
- [x] Commit all increment artifacts on `main`.

## Completion criteria

Exact-end and shared-target references decode consistently for all encodings; unaligned and beyond-region references fail deterministically without consuming payload after the extended header. No test pass is claimed without actual Go command output.


## CI evidence

- Go CI Run `50316284698` (#1749), Job `155207104875`, and Runner Diagnostic Run `50316284790` (#1363), Job `155207106459`, completed as failure with empty step lists.
- No Go command output is available. Formatting and test execution remain unverified; no pass is claimed.
