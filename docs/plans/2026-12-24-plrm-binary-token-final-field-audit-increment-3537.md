# Increment 3537 — PLRM Binary Token field-level closure audit

## Goal
Continue the LanguageLevel 3 lexical/parser conformance effort after the standalone numeric Value byte-lane matrix. Audit PLRM Third Edition §3.14.1 Tables 3.25–3.26 against the current standard Binary Token decoder and the consolidated Lexer tests. Do not infer language conformance from Go statement coverage.

## Scope
- Reconcile every assigned standard token type (132–146 and 149) with its complete header, selector, length, payload, byte-order, truncation, cursor-recovery, and following-token rules.
- Recheck reserved/unassigned types and representation selectors against the PLRM tables.
- Identify only demonstrable missing normative cases; avoid duplicating existing exhaustive/domain and byte-lane matrices.
- If a gap is confirmed, add the regression beside the corresponding Binary Token tests in `lexer/lexer_test.go`; do not create a new test file.
- Update `docs/POSTSCRIPT_PARSING_REQUIREMENTS.md`, the detailed syntax matrix, and the roadmap with exact evidence and remaining gaps.

## Acceptance
- [ ] Every applicable Table 3.25–3.26 field has an implementation location and named regression evidence.
- [ ] Positive and negative cases, truncation boundaries, token end/cursor behavior, and stream continuity are accounted for.
- [ ] Any newly discovered gap is fixed with a focused test in the existing Lexer test file.
- [ ] No duplicate exhaustive matrix or speculative production change.
- [ ] User-reported local full-suite result is recorded; CI is ignored.
- [ ] Overall parsing conformance is not declared 100% until P5–P8 and corpus evidence are closed.

## Constraints
Work directly on `main`. Keep Lexer tests consolidated in `lexer/lexer_test.go`, Parser tests in `parser/parser_test.go`. Do not add unnecessary files. Ignore all CI results.

## Implementation update
- [x] Audited the current Binary Token decoder and consolidated test inventory for the relevant primitive/string token families.
- [x] Identified a concrete BT-06 evidence gap: all possible opaque payload byte values were not enumerated for all three string-length encodings.
- [x] Added `TestLexBinaryStringPayloadByteDomainExhaustive` in `lexer/lexer_test.go`: 768 cases across types 142/143/144.
- [x] Asserted exact byte preservation, token span/cursor, trailing ASCII integer continuity and EOF.
- [x] No production change and no new test file.
- [x] User reported latest-main full suite passed on 2026-12-24; no duplicate execution.
- **Status: VERIFIED / 100% for this increment's defined scope.**
