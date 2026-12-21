# Increment 2002 — Nested and empty interval view copy

## Scope
Cover multi-level getinterval views and zero-length source/destination combinations for Procedure- and Array-backed storage.

## Changes
- Added TestNestedAndEmptyIntervalViewCopy to vm/vm_test.go.
- Verified nested Procedure source and nested Array destination views copy into the correct parent backing offsets.
- Verified an empty Procedure interval source succeeds and leaves the destination backing unchanged while returning the exact destination view.
- Verified a non-empty source cannot be copied into an empty nested Procedure destination and preserves both stack and parent storage.
- Reused the existing VM test file; no production change or additional test file.

## Validation
- [ ] gofmt
- [ ] Focused and full Go tests
- [ ] Race detector
- [ ] Configured fuzz jobs
- [ ] Vet and coverage
- [ ] Hosted CI terminal result
