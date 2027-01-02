# Increment 2031 — Nested mark scope counting and clearing

## Scope
Exercise nested PostScript mark semantics with a lower-stack prefix: `counttomark` must count only operands after the nearest mark, and `cleartomark` must remove that mark and its suffix while preserving the enclosing mark scope and unrelated prefix.

## Regression
- Extend the existing `TestMarkClearToMarkAndCountToMark` in `vm/vm_test.go`.
- Set up a lower sentinel, outer mark, outer-scope operand, inner mark, and inner-scope operands.
- Assert inner count, clear only the inner scope, then assert the exact remaining stack.
- Assert outer count after inner clearing, clear the outer scope, and assert the lower sentinel remains untouched.
- No new test file; change production code only if the regression exposes a defect.

## Acceptance
- [x] Asserted inner `counttomark` counts only two operands after the nearest mark.
- [x] Asserted inner `cleartomark` preserves the outer mark, outer operand, and lower sentinel.
- [x] Asserted outer count remains correct after inner clearing, and outer clearing preserves the lower sentinel.
- [x] Extended `TestMarkClearToMarkAndCountToMark` in `vm/vm_test.go`; no new test file or production change.
- [x] Added regression in gofmt-compatible style.
- [ ] Focused/full tests, Race, configured Fuzz, Vet, coverage, and hosted CI terminal result.

## Status
Regression implementation committed on `main` (`d8ae8cf`). Runtime validation unavailable through the GitHub editing workflow; no test pass is claimed.
