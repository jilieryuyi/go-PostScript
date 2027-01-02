# Increment 1049 — ASCII85 partial tuple overflow coverage

Date: 2026-12-20
Branch: `main`
Base: `b513707dbedfd0cbc1ce182d16ff27a531426bdf`

## Goal

Close the uncovered partial-tuple overflow branch in ASCII85 validation using a focused regression in the existing Lexer test module.

## Checklist

- [x] Archive plan before implementation.
- [x] Confirm CI #3132 reported Lexer statement coverage at 99.7%; `validateASCII85` was 95.7%.
- [x] Add `<~uu~>` to the existing ASCII85 overflow test; padding its two-digit tuple to five digits exceeds the unsigned 32-bit maximum. Commit `dbd1a4e66b7bcc6145ca49ab612db328ad3df508`.
- [ ] Run focused Lexer tests and collect updated Lexer coverage; Go CI #3138 (50519453924) remains queued with its test job not yet allocated.
- [ ] Inspect Go CI and verify whether the remaining scanner/decoder branch is reachable; do not weaken validation or add artificial hooks solely to inflate coverage.
- [ ] Update the plan and development records with verified coverage and CI state.

## Guardrails

- Keep Lexer tests consolidated in `lexer/lexer_test.go`.
- No new test file.
- Preserve strict PostScript ASCII85 semantics; `z` remains valid only at tuple boundaries.
- Do not claim coverage improvement without a fresh coverage report.
