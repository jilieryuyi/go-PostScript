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
- [ ] Nearest-mark count semantics are explicit for nested marks.
- [ ] Clearing an inner mark preserves enclosing scope and lower stack prefix.
- [ ] Clearing the outer mark preserves unrelated lower operands.
- [ ] Existing grouped test reused; no excess test files.
- [ ] gofmt, focused/full tests, Race, configured Fuzz, Vet, coverage, and hosted CI verified where available.

## Status
Plan created; regression implementation pending. Runtime validation unavailable through the GitHub editing workflow.
