# Increment 2335 — Failed Close capabilities across access modes

## Goal
Verify failed Close revokes every available I/O capability consistently for ReadOnly, WriteOnly, and ReadWrite files.

## Scope
- Add a table-driven subtest to the existing TestFileCloseLifecycleAndConcurrentRead in object/object_test.go.
- Check expected capabilities before Close for each access mode.
- Inject an underlying Close error and verify Access remains unchanged, IsClosed is true, and both CanRead and CanWrite are false.
- Keep coverage in the existing object test file; no production changes and no new test file.

## Acceptance
- [x] Cover ReadOnly, WriteOnly, and ReadWrite modes.
- [x] Verify initial capabilities for each mode.
- [x] Verify failed Close preserves access mode while revoking both capabilities.
- [x] Verify endpoint Close is attempted exactly once.
- [ ] Run focused lifecycle test, go test ./object -count=1, and go test ./... -count=1 -v -timeout 10s locally; ignore CI.

## Status
Table-driven regression coverage added and source re-read. Local Go runtime validation pending.

## Implementation
- Test change: a24ba65c3a2d1a5d14250fdff826ceb251efd003.
