# Increment 1225 — Lexer numeric grammar audit

Date: 2026-12-20
Branch: main
Base HEAD: 1cc4230eae741d8779582137592d7909ff22103e

## Objective
Audit PostScript numeric token classification, radix semantics, decimal integer promotion, real-number syntax, overflow behavior, and fallback from numeric-looking words to executable names.

## Evidence
- Canonical CI #3351 (run ID 50555155724) is still `queued` for SHA `a4516838dff463e1bc3b00c1c4806b2e35cf6c06`; updated at `2026-12-19T23:42:27Z`.
- Its only job 155992811266 is `queued`, has 0 steps, and has no execution log or coverage artifact.
- Inspected `scanWord`, `parseNumber`, `numericSyntax`, `radixDigits`, `signedDecimalDigits`, and `realSyntax`.
- Inspected existing grouped regression tests for PLRM number forms, numeric lookalikes, radix bounds, uint64 overflow, decimal int64 promotion, real overflow, malformed exponent forms, and all supported radix digit values.
- Checked Adobe's PLRM 3rd edition description of radix numbers: `base#number`, base 2–36, unsigned integer semantics, and two's-complement representation. Existing `ParseUint` then int64 reinterpretation matches this representation; signed radix digits are not part of the described grammar.
- The current tests already assert that a sign before the radix prefix (e.g. `+16#FF`) is invalid. This is consistent with the documented radix-number form.
- No concrete current-main numeric grammar defect was established by source review and the published grammar evidence.

## Decisions
- Do not modify numeric conversion behavior without a demonstrated conformance failure.
- Keep numeric grammar regression cases grouped in `lexer/lexer_test.go`.
- Preserve exact 100.0% Lexer and Parser statement coverage enforcement.
- Do not claim tests or coverage passed; no runner execution has occurred.

## Checklist
- [x] Verify base main SHA and canonical CI status.
- [x] Audit integer, real, radix, and name-fallback classification.
- [x] Compare radix representation against Adobe PLRM 3rd edition.
- [x] Review grouped numeric boundary and overflow regressions.
- [x] Confirm no justified source change from available evidence.
- [x] Archive plan and update development tracking files.
- [ ] Run gofmt and go test ./... on current main.
- [ ] Obtain Lexer and Parser coverage profiles and close actual uncovered statements to 100.0%.
- [ ] Run race, fuzz, and vet stages; fix reproducible failures.

## Next increment
Increment 1226: review lexical token boundaries and name/numeric ambiguity around PostScript delimiters, comments, slash-prefixed names, and binary-token introducers; use the existing Lexer test file and only patch reproducible deviations.
