# Increment 632 — BOS character-data offset and length extremes

- Date: 2026-12-19
- Branch: `main`
- Status: Implemented; CI job failed before any steps ran; local Go tests not executed
- Module: `lexer`
- Scope: exercise 16-bit Name/String lengths and 32-bit offsets at boundary values, including arithmetic-overflow-shaped inputs and header-size variants.
- Test placement: append to `lexer/lexer_test.go`; do not create a separate test file.
- Production changes: only when a test demonstrates a concrete decoding defect.
- Acceptance criteria:
  - [x] Added maximum uint16 Name/String length rejection cases.
  - [x] Added maximum uint32 offset and offset-plus-maximum-length rejection cases.
  - [x] Added exact-end and final-byte valid range cases.
  - [x] Added equivalent payload decoding checks for ordinary and extended headers.
  - [x] CI Go run `50438675231` failed; its only job had `steps=[]`, so no test command/output was produced and the root cause is unknown. Runner Diagnostic `50438675251` was queued at lookup time. Local `gofmt`, `go test ./lexer`, and `go test ./...` were not executed; no passing result is claimed.
