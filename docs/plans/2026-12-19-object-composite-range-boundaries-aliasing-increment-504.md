# Increment 504 — composite range boundaries and aliasing

## Goal
Harden the new Array/String PutRange APIs at integer boundaries and prove overlapping source slices behave like memmove. Confirm String ranges are byte-oriented for UTF-8 data.

## Checklist
- [x] Inspect PutRange and existing String byte-length semantics.
- [x] Avoid overflow in invalid-range diagnostics at maximum integer indices.
- [x] Add direct overlapping-slice tests for Array.PutRange and String.PutRange.
- [x] Add UTF-8 byte-range test proving byte offsets and unchanged surrounding bytes.
- [x] Add empty-range-at-end and maximal-index rejection tests.
- [ ] Run gofmt, go test ./object, go test ./vm, and go test ./....
- [x] Inspect CI and record outcome.

## Semantics
PutRange is byte-indexed for String and element-indexed for Array. Invalid requests must not mutate storage. Overlapping source/destination slices must retain Go copy's overlap-safe semantics.

## Validation
Do not mark tests passed unless executed. CI failures do not block subsequent increments.

## CI and local validation
- Go CI Run `50412499338` and Runner Diagnostic Run `50412498986` both failed. Both jobs returned `steps=null`; log downloads returned `BlobNotFound`. Root cause is unavailable.
- Local `gofmt`, `go test ./object`, `go test ./vm`, and `go test ./...` were not executed. No test pass is claimed.
