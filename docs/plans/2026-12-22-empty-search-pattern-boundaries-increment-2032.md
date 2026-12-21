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
- [x] Empty seek matches at offset zero for both operators; assertions cover empty prefix/match and full source suffix.
- [x] Empty source plus empty seek returns a successful match with three empty string views.
- [x] Non-empty seek against empty source returns false and preserves original source identity/content.
- [x] Asserted success/failure stack depths and result order.
- [x] Extended `TestSearchAndAnchorSearchReturnPostScriptStackOrder` in `vm/vm_test.go`; no new test file or production change.
- [x] Added regression in gofmt-compatible style.
- [ ] Focused/full tests, Race, configured Fuzz, Vet, coverage, and hosted CI terminal result.

## Status
Regression implementation committed on `main` (`2774c3b`). Runtime validation unavailable through the GitHub editing workflow; no test pass is claimed.
