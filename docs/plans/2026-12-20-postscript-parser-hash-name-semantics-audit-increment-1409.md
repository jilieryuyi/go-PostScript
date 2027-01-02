# Increment 1409 — Parser hash-name semantics audit

Date: 2026-12-20
Branch: `main`

## Goal
Align Parser integration tests and fuzz properties with PostScript name semantics: `#` is an ordinary name byte, not a PDF `#xx` escape. Increment 1404 corrected the lexer, but a follow-up audit found stale Parser tests still asserting PDF decoding and malformed-escape errors.

## Planned work
- [x] 1409.1 Rechecked CI #3584/#3585: both were queued without execution and were cancelled/superseded by later same-ref commits.
- [x] 1409.2 Audited Parser fixtures containing name-like #xx spellings and identified stale PDF decode/error expectations.
- [x] 1409.3 Updated grouped Parser tests for raw hash-byte preservation across nested structures and source spans.
- [x] 1409.4 Replaced the PDF escape oracle with the PostScript raw-name byte property.
- [x] 1409.5 Updated obsolete test names/integrated fixtures; no Parser production changes were needed.
- [ ] 1409.6 Validate via GitHub Actions and inspect all executed steps/logs. Runs #3584/#3585 were cancelled before execution; replacement validation remains pending.
- [x] 1409.7 Updated this plan and repository progress documents with verified completion markers.

## Constraints
- Work on `main` only.
- Keep Parser tests grouped in `parser/parser_test.go`; do not create additional test files.
- Preserve byte-exact name spellings and source spans.


## Progress checkpoint — 2026-12-20
- Parser name semantics and regression/fuzz updates are committed on main.
- CI validation remains incomplete because the relevant queued runs were cancelled/superseded before runner execution.
- Follow-up BOS fixture inconsistency is tracked separately in Increment 1410.
