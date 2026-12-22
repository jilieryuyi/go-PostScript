# Increment 2087 — flushfile retry preserves lower operands

## Scope
Verify the complete operand-stack contract for a transient `flushfile` failure and successful retry: the file operand is retained on failure and consumed on success, while unrelated lower stack entries remain untouched.

## Changes
- Extended `TestFlushFileOperatorRecoversAfterTransientFlushError` in the existing `vm/vm_test.go`.
- Added a lower-stack integer sentinel before the file operand.
- Verified the first failed `flushfile` preserves both sentinel and file operand in their original order.
- Verified the successful retry consumes only the file operand and leaves the sentinel.
- Kept the regression in the existing VM test file; no production change or additional test file.

## Validation
- [x] Regression assertion authored.
- [ ] Focused/full Go tests, Race, configured Fuzz, Vet, coverage, and hosted CI terminal validation pending.
- Source commit: `99f774d1b02a233b8c294c66077a150e19589d04`.

## Status
Test authoring complete; runtime and hosted CI validation pending.
