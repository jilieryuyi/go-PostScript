# Increment 1315 — Standalone binary-token error recovery

- Date: 2026-12-20
- Branch: main
- Workstream: PS-001 — Lexer and structural parser
- Status: regression coverage committed; execution pending

## Review
Existing tests covered the diagnostics for reserved standalone binary-token representations but did not verify that the scanner can continue from the byte immediately following each malformed token. The existing table was extended rather than creating a new test file.

## Changes
- [x] Extend TestLexBinaryRejectsReservedRepresentations for invalid fixed-point selector, invalid binary boolean payload, and invalid homogeneous-array selector.
- [x] Append a valid PostScript integer to each malformed source and assert Next resumes at the exact expected offset.
- [x] Assert the recovered token is integer 42 with the expected source span, then verify EOF at the end of input.
- [x] Keep all tests in lexer/lexer_test.go.
- [ ] Run gofmt and focused Lexer test.
- [ ] Run go test ./..., race, vet, fuzz, and Parser/Lexer coverage.
- [ ] Confirm CI execution and repair demonstrated failures.

## Validation
Test commit: b8fc9cf6a418c4b7a2b125743d14c983773819a5.
No local Go execution is available; no test pass is claimed. Go CI #3474 (`50579896311`) for the previous commit remains queued without logs. No workflow run was returned for this increment's test commit at archive time.

## Acceptance
Each covered malformed standalone binary token has an explicit, deterministic recovery boundary and does not consume the following valid PostScript integer.
