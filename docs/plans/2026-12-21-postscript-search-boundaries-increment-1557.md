# Increment 1557 — search / anchorsearch boundaries and atomicity

## Goal
Complete boundary and stack-capacity coverage for PostScript search and anchorsearch.

## Scope
- Empty search strings and empty source strings.
- First, last, full-string and repeated-match cases; search selects first occurrence.
- anchorsearch only matches at offset zero.
- Match-result stack overflow must preserve both input operands and source bytes.
- Keep tests in existing vm/vm_test.go.

## Acceptance
- [ ] Boundary and empty-string results match PostScript stack order.
- [ ] Repeated matches select the first occurrence.
- [ ] anchorsearch rejects non-prefix matches without changing source identity.
- [ ] Insufficient result stack capacity fails atomically.
- [ ] Hosted CI is inspected and recorded.
