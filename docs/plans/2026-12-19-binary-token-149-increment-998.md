# Increment 998 — Binary token 149 classification regression

Date: 2026-12-19
Branch: `main`

## Finding
The historical Go CI output reported that the one-byte type-149 fixture produced a truncated binary-token diagnostic while a test expected an unassigned marker. Inspection of the current `lexer/binary.go` dispatch confirms:

- 147 and 148 are explicitly unsupported Display PostScript encoded user-name tokens.
- 149 is implemented as the homogeneous-number-array token. It reads a three-byte header after the introducer, so a one-byte source is necessarily truncated.
- 150–159 are unassigned token introducers.

The test's blanket expectation for every type other than 147/148 was stale and incorrectly included supported type 149.

## Changes

Updated the existing test branch to distinguish 147/148 unsupported, 149 truncated-header, and 150–159 unassigned. No production code changed and no new test file was added.

## Checklist

- [x] Verify current dispatch semantics.
- [x] Correct the regression expectation.
- [x] Commit directly to `main`.
- [ ] Run focused Lexer tests.
- [ ] Obtain fresh full Go CI results and triage any remaining failures.

## Verification

Test-only commit: `6764ae09af517101e18f4a48eb780ccf0798bfc9`.
No test pass is claimed; hosted CI remained queued/pending during this increment.
