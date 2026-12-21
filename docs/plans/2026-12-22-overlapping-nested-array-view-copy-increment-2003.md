# Increment 2003 — Overlapping nested Array view copy

## Scope
Verify stable snapshot semantics for overlapping nested Array interval views and visibility through aliases.

## Changes
- Added TestNestedArrayViewCopyOverlapAndSiblingVisibility to vm/vm_test.go.
- Created nested source and destination views over one parent Array with a one-element offset overlap.
- Verified copy uses the original source snapshot rather than cascading overwritten values.
- Verified exact destination-view result, parent backing values, and an independently-created sibling view.
- Kept tests grouped in vm/vm_test.go; no production change or new test file.

## Validation
- [ ] gofmt
- [ ] Focused and full Go tests
- [ ] Race detector
- [ ] Configured fuzz jobs
- [ ] Vet and coverage
- [ ] Hosted CI terminal result
