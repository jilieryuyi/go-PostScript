# Increment 2085 — write operator recovery after zero-byte errors

## Scope
Verify that a transient writer error which accepts zero bytes does not poison a writable file or consume the operands, and that a subsequent execution can succeed.

## Changes
- Added a fail-once writer test helper in the existing `vm/vm_test.go`.
- Added table-driven recovery coverage for `write`, `writestring`, and `writehexstring`.
- For each operator, the first call returns a configured error with zero bytes accepted; tests assert the error is propagated, output remains empty, operands remain unchanged, and the file remains writable.
- The second call succeeds; tests assert the exact expected output and complete operand consumption.
- No production changes and no additional test files.

## Validation
- [x] Regression tests authored in existing VM test file.
- [ ] Focused/full Go tests, Race, configured Fuzz, Vet, coverage, and hosted CI terminal validation pending.
- Source commit: `cf130f6299a22a7e73a23879e11e04dbee62abb7`.

## Status
Test authoring complete; execution and hosted CI validation pending.
