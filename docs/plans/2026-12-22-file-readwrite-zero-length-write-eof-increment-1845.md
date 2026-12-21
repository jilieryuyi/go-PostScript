# Increment 1845 — zero-length writes preserve shared-stream EOF

## Goal
Verify that a zero-length write does not invalidate an already observed EOF on a shared ReadWrite endpoint, while a later successful non-empty write does.

## Changes
- Reuse the existing bytes.Buffer shared-endpoint fixture pattern.
- Add the regression to object/object_test.go, keeping File tests consolidated.
- Assert EOF remains latched after Write(nil), then verify a subsequent successful append clears EOF and makes the appended byte readable.
- No production change and no additional test file.

## Progress
- [x] Add the regression to object/object_test.go.
- [x] Assert the exact EOF state remains unchanged after the zero-length write.
- [ ] Run gofmt and focused/full Go tests.
- [ ] Run Race, configured Fuzz, Vet, coverage gates, and hosted CI.

Status: implementation committed; validation pending.
