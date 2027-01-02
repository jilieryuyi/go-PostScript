# Increment 213 — Parser nil and empty slice snapshot semantics

## Goal

Verify that Parser snapshot cloning preserves the semantic distinction between nil slices and non-nil empty slices when the slice has zero capacity and therefore no backing-storage region to register.

## Findings

- `cloneTokenValueWithSeen` has separate nil and non-nil paths for `[]any` and `[]byte`.
- Zero-capacity slices are intentionally excluded from backing-region discovery because they have no addressable element storage.
- The non-nil path still must preserve a non-nil empty slice; this behavior is not directly asserted by the existing zero-length positive-capacity alias test.

## Scope

- Add one focused test to the existing `parser/parser_test.go`.
- Construct a Parser snapshot containing nil and non-nil empty `[]any` and `[]byte` payloads.
- Assert nilness, length, and capacity for each cloned payload.
- Assert the caller-owned root graph remains unchanged.
- Change production code only if the new test exposes a reproducible defect.

## Checklist

- [x] Review nil and non-nil zero-capacity clone branches for `[]any` and `[]byte`.
- [x] Archive this increment plan before implementation.
- [x] Add `TestNewPreservesNilAndEmptySliceSemantics` to the existing `parser/parser_test.go`; cover nil and non-nil empty `[]any` / `[]byte` payloads.
- [x] Update development plan, status, and log.
- [ ] Run gofmt and focused/full Go tests: no executable Go checkout or command output is available; validation remains unverified.
- [x] Inspect CI: Go CI Run 50321652138 / Job 155225797014 and Runner Diagnostic Run 50321652231 / Job 155225798074 both failed; Jobs API returned empty steps and null logs URLs, so no diagnostic output is available.

## Completion criteria

Parser snapshots preserve nil slices as nil and non-nil zero-length/zero-capacity slices as non-nil for both supported mutable slice payload types, without modifying caller-owned values.
