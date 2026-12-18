# Increment 195 — BOS extended-length integer boundary recovery

## Goal

Exercise the full unsigned 32-bit extended sequence length at values that are easy to mishandle when converting to the host `int`, and verify error recovery after the extended header.

## Scope

- Add a table-driven regression test to the existing `lexer/lexer_test.go` BOS tests.
- Cover BOS token types 128–131 and both endian encodings.
- Exercise extended lengths 0, 7 (smaller than the 8-byte extended header), 0x80000000, and 0xffffffff.
- Assert the precise error class/message and that the scanner resumes after the complete 8-byte BOS header without consuming the following Name.
- Keep tests in the existing file; no production changes unless a defect is demonstrated.

## Checklist

- [x] Add focused extended-length boundary recovery test.
- [ ] Run gofmt and focused test if Go execution is available.
- [ ] Run `go test ./...`; record actual output or environment limitation.
- [x] Update development plan, status, and log.
- [x] Record CI evidence separately; infrastructure failure does not block progress.
- [x] Commit all increment artifacts on `main`.

## Completion criteria

All four BOS variants reject undersized and out-of-input extended lengths without integer truncation or accidental payload consumption. The following Name and repeated EOF have deterministic spans. No test pass is claimed without actual Go command output.


## CI evidence

- Go CI Run `50315291037` (#1746), Job `155203664051`, and Runner Diagnostic Run `50315291222` (#1360), Job `155203663659`, completed as failure with empty step lists.
- No Go command output is available. Formatting and test execution remain unverified; no pass is claimed.
