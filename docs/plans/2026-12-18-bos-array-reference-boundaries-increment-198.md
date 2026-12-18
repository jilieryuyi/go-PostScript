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

- [ ] Add focused four-encoding array-boundary regression test.
- [ ] Run gofmt and focused test if Go execution is available.
- [ ] Run `go test ./...`; record actual output or environment limitation.
- [ ] Update development plan, status, and log.
- [ ] Record CI evidence separately; infrastructure failure does not block progress.
- [ ] Commit all increment artifacts on `main`.

## Completion criteria

Exact-end and shared-target references decode consistently for all encodings; unaligned and beyond-region references fail deterministically without consuming payload after the extended header. No test pass is claimed without actual Go command output.
