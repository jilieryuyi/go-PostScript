# Increment 2320 — File.CloseError retained terminal result

## Goal
Cover the public CloseError accessor contract: preserve the original terminal Close failure after endpoints are released and repeated Close becomes a no-op.

## Scope
- Extend existing `TestFileClosePreservesNestedFlushAndCloseErrorCauses` in `object/object_test.go`.
- Assert `CloseError()` preserves both nested Flush and Closer causes and both contextual wrappers after Close.
- Assert repeated Close returns nil without erasing the cached CloseError.
- Assert a successful Close has a nil CloseError, and nil receiver behavior is safe.
- No new test file or redundant test function; production changes only if tests expose a defect.

## Results
- [x] Extended existing combined-error Close test to assert CloseError retains both nested causes and wrappers after endpoint release.
- [x] Asserted repeated Close returns nil without erasing the cached terminal error.
- [x] Asserted successful Close and nil receiver CloseError both return nil.
- [x] Reused object/object_test.go; no new test file and no production change.
- [ ] Local Go tests pending; ignore CI results.