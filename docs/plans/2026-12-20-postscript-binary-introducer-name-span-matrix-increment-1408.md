# Increment 1408 — Binary-token introducer name-span matrix

Date: 2026-12-20
Branch: `main`

## Goal
Strengthen the existing exhaustive 0x80–0x9f binary-token introducer boundary test. It already checks all three name classes and the scanner cursor; extend the same grouped test to assert the complete token source spelling and byte-based source positions.

## Planned work
- [x] 1408.1 Recheck CI run 50603482976; it remained pending/queued with no steps and was cancelled by the new source commit under cancel-in-progress.
- [x] 1408.2 Extend the existing `TestLexerEveryBinaryIntroducerTerminatesWordAndName` in `lexer/lexer_test.go`; no new test function or file was needed.
- [x] 1408.3 For each byte 0x80–0x9f and each of executable, literal, and immediately-evaluated names, assert Kind, Value, exact Text, Start, End, and that the scanner cursor stops immediately before the introducer.
- [x] 1408.4 Keep byte offsets and columns explicit; do not parse the binary introducer payload as part of this boundary-only assertion.
- [ ] 1408.5 Validate through GitHub Actions and inspect all executed steps/logs; fix failures and do not claim unexecuted tests passed. Run `50603764319` targets source SHA `a887d90f69ac46ea8c24c2deb690fd1659913267`; latest observed status queued.
- [x] 1408.6 Update plan/status/log with evidence-based completion markers.

## Constraints
- Work on `main` only.
- Keep Lexer tests grouped in `lexer/lexer_test.go`.
- Avoid production-code changes unless the test exposes a concrete defect.
- CI run 50603482976 targets `9b4774a5b2d3aa5a39c851982d9b0c4db4c5a487`; latest observed status pending with its job queued and no steps.
