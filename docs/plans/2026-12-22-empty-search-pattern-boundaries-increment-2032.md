# Increment 2032 — Empty-pattern search boundaries

## Scope
Lock down PostScript `search` and `anchorsearch` behavior for empty search strings and empty source strings, including zero-length substring views and stack result ordering.

## Regression
- Extend the existing `TestSearchAndAnchorSearchReturnPostScriptStackOrder` in `vm/vm_test.go`.
- Add `search` and `anchorsearch` cases where the seek string is empty and source is non-empty; both should match at the start with empty pre/match and the full source as post.
- Add empty-source/empty-seek cases; both should return a successful match with three empty string views.
- Add empty-source/non-empty-seek cases; both should return the original empty source and false.
- Assert exact stack depth and returned strings in each case.
- No new test file; production changes only if the tests reveal a defect.

## Acceptance
- [ ] Empty seek matches at offset zero for both operators.
- [ ] Empty source plus empty seek returns a successful zero-length match.
- [ ] Non-empty seek against empty source returns false without changing source contents.
- [ ] Existing grouped test reused; no excess test files.
- [ ] gofmt, focused/full tests, Race, configured Fuzz, Vet, coverage, and hosted CI verified where available.

## Status
Plan created; regression implementation pending. Runtime validation unavailable through the GitHub editing workflow.
