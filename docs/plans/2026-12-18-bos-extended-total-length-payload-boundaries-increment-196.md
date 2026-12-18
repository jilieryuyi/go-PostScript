# Increment 196 — BOS extended total-length and payload boundary consistency

## Goal

Verify that the extended 32-bit total-size field is interpreted consistently against the 8-byte header, available input, and actual payload, with deterministic token boundaries.

## Scope

- Add table-driven coverage to existing `lexer/lexer_test.go`; do not create a new test file.
- Cover BOS token types 128–131 and their matching endianness.
- Case A: total size equals the extended header size (8), with nonzero top-level count; require a decode/record-region error and ensure following source bytes remain available.
- Case B: total size exactly equals the complete input (16 = 8-byte header + one 8-byte Integer object record); require successful BOS token and exact end position.
- Case C: total size exceeds available input by one byte (17 vs 16); require truncation error and verify the bytes after the header are not consumed.
- Assert error anchoring, token spans, metadata/value for the valid case, and stable EOF.
- No production-code changes unless a defect is demonstrated.

## Checklist

- [x] Add focused boundary consistency test to `lexer/lexer_test.go`.
- [ ] Run gofmt and focused test if Go execution is available.
- [ ] Run `go test ./...`; record actual output or environment limitation.
- [x] Update development plan, status, and log.
- [x] Record CI evidence separately; infrastructure failures do not block progress.
- [x] Commit all increment artifacts on `main`.

## Completion criteria

All four BOS variants agree on extended total-size semantics. Exact-input valid sequences consume precisely their declared bytes; invalid header-only and overlong declarations preserve subsequent source data and deterministic recovery positions. No test pass is claimed without actual Go command output.


## CI evidence

- Go CI Run `50315607803` (#1747), Job `155204777302`, and Runner Diagnostic Run `50315607859` (#1361), Job `155204774605`, completed as failure with empty step lists.
- No Go command output is available. Formatting and test execution remain unverified; no pass is claimed.
