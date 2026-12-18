# Lexer token-kind stringification — Increment 222

## Goal

Close the token-kind diagnostic stringification test gap without expanding the test-file footprint.

## Audit

- `Kind.String` maps every public token kind to its diagnostic spelling and falls back to `Illegal` for unknown numeric values.
- Existing `lexer/lexer_test.go` contains no direct assertions for this mapping.
- This is a focused Lexer contract test; no production change is expected.

## Checklist

- [x] Inspect `Kind` constants and the complete `Kind.String` switch.
- [x] Confirm the existing Lexer test file is the correct module-local location.
- [x] Archive this incremental plan before implementation.
- [ ] Add a table-driven test for every declared Kind plus an unknown value to `lexer/lexer_test.go`.
- [ ] Run gofmt and focused Lexer tests when a Go execution environment is available; record unverified status otherwise.
- [ ] Update Lexer coverage tracking, development plan, status, and log.
- [ ] Inspect CI diagnostics without blocking subsequent increments.

## Acceptance

Every declared Kind returns its documented spelling, an unknown Kind returns `Illegal`, and no new test file or production-code change is introduced.
