# Increment 310 — CopyFrom late validation failure atomicity

## Goal
Verify that Dictionary.CopyFrom validates the complete source before applying any replacement or append, including when a malformed key appears after otherwise valid source entries.

## Audit
- Existing tests cover successful mixed replacement/append order, destination-capacity overflow atomicity, access failures, self-copy, and a malformed NaN source key.
- The malformed-key test currently has only one invalid source entry; it does not prove that a later malformed entry cannot leave an earlier valid replacement or append partially applied.
- CopyFrom currently validates all source keys and calculates required capacity before mutating the destination; this invariant deserves an explicit regression.

## Scope
- Add one focused test to existing `object/object_test.go`; no new test file.
- Construct a source with a valid key that replaces a destination entry, a valid source-only key that would append, and then a malformed NaN key injected directly into the package-private source entries.
- Call CopyFrom and require failure.
- Assert destination entries, insertion order, length, logical capacity, and existing values remain exactly unchanged.
- No production changes unless the test exposes a defect.

## Checklist
- [x] Audit existing CopyFrom success, capacity failure, malformed-key, and access tests.
- [x] Archive this incremental plan before implementation.
- [x] Add `TestDictionaryCopyFromLateMalformedKeyIsAtomic` to existing `object/object_test.go`.
- [ ] Run gofmt, focused object test, and `go test ./...` if execution is available; otherwise retain unverified status.
- [x] Inspect GitHub Actions: Go CI run 50359482493 and Runner Diagnostic run 50359482538 both failed; jobs returned `steps: null`, log downloads returned HTTP 404 BlobNotFound, and no test output is available. CI failure is non-blocking.
- [x] Update `docs/DEVELOPMENT_PLAN.md`, `docs/DEVELOPMENT_STATUS.md`, and `docs/DEVELOPMENT_LOG.md`.

## Validation
The test fails if CopyFrom applies any earlier valid replacement or append before discovering a later malformed source key.


## CI follow-up
- Go CI run 50359482493 and Runner Diagnostic run 50359482538 both concluded `failure`.
- Jobs 155357483333 and 155357482365 returned `steps: null`; log downloads returned HTTP 404 BlobNotFound. No test output is available; failure cause remains unknown.
- Local gofmt, focused object test, and `go test ./...` remain unexecuted/unverified.
