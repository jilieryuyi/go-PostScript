# Increment 1424 — Binary-token error recovery boundaries

Date: 2026-12-20
Branch: `main`

## Goal
Extend malformed binary-token coverage beyond `All()` rejection. Verify that incremental `Next()` reports malformed binary headers/values and resumes at the precise byte following the consumed portion, without interpreting opaque payload bytes as token introducers.

## Plan
- [x] 1424.1 Recheck `main` and inspect CI #3602 progress.
- [x] 1424.2 Audit `scanBinary` and existing binary-token error tests; identify missing incremental recovery assertions.
- [ ] 1424.3 Add table-driven recovery cases for invalid binary boolean values, invalid fixed-point representation bytes, and invalid homogeneous-array representation bytes.
- [ ] 1424.4 Assert error type/message, exact following-name span, and stable EOF.
- [ ] 1424.5 Update plan/status/log and inspect hosted CI.

## Acceptance
- Each malformed binary token returns `*LexError` with the expected message prefix.
- The next ordinary ASCII name is read from the exact post-header/post-value offset.
- EOF position is stable after recovery.
- Keep coverage in existing `lexer/lexer_test.go`; no new test file or production changes unless a defect is demonstrated.

## Validation
CI #3602 was in progress at audit time. Formatting, focused/full tests, coverage, Race, Fuzz, and Vet are not claimed until their actual results are observed.
