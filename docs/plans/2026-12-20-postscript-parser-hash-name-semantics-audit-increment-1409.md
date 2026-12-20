# Increment 1409 — Parser hash-name semantics audit

Date: 2026-12-20
Branch: `main`

## Goal
Align Parser integration tests and fuzz properties with PostScript name semantics: `#` is an ordinary name byte, not a PDF `#xx` escape. Increment 1404 corrected the lexer, but a follow-up audit found stale Parser tests still asserting PDF decoding and malformed-escape errors.

## Planned work
- [ ] 1409.1 Recheck the latest CI run 50603764319; record exact queue/execution state and whether it was superseded.
- [ ] 1409.2 Audit every Parser test fixture containing name-like `#xx` spellings and identify stale decode/error expectations.
- [ ] 1409.3 Update existing grouped tests in `parser/parser_test.go` to assert raw hash-byte preservation, including nested arrays/dictionaries/procedures and source spans.
- [ ] 1409.4 Replace the PDF-name-escape fuzz oracle with a PostScript raw-name byte round-trip property, filtering only bytes that are syntactic delimiters, whitespace, or binary-token introducers.
- [ ] 1409.5 Update obsolete test names and integrated lexical fixtures; do not change parser production code unless a real implementation defect is exposed.
- [ ] 1409.6 Validate via GitHub Actions, inspect all executed steps/logs, and fix any failures. Never report queued/unexecuted tests as passing.
- [ ] 1409.7 Incrementally update this plan, DEVELOPMENT_PLAN.md, DEVELOPMENT_STATUS.md, and DEVELOPMENT_LOG.md with verified completion markers.

## Constraints
- Work on `main` only.
- Keep Parser tests grouped in `parser/parser_test.go`; do not create additional test files.
- Preserve byte-exact name spellings and source spans.
