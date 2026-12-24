# Increment 3530 — Native BOS first character-data byte regression

Date: 2026-12-24

## Goal
Make the first legal native-byte-order character-data offset (8) an explicit regression case, separate from the exhaustive offset-byte-lane matrix.

## Scope
- Keep the regression beside the existing BOS lexer tests in `lexer/lexer_test.go`.
- Select the native BOS token variant from the host byte order and encode the offset with `binary.NativeEndian`.
- Assert that a one-record string object with character data beginning at byte 8 decodes to exactly one object containing `"x"`.
- Do not change production parsing behavior unless this isolated regression demonstrates a real parser defect.

## Acceptance
- Static review confirms the test uses the host-native token variant and native-endian header/offset.
- Local `go test ./... -count=1 -v -timeout 300s` result is pending user execution; no test success is claimed here.
- CI results are ignored per project instruction.

## Progress
- [x] Regression test added to the existing lexer test file (no new test file).
- [x] Committed on `main`.
- [ ] Await local full-suite validation.
