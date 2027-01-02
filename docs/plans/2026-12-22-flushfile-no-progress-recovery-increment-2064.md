# Increment 2064 — flushfile no-progress recovery

## Scope
Verify that flushfile terminates on a non-conforming Reader that repeatedly returns (0, nil), propagates io.ErrNoProgress, and preserves the live file operand and underlying resource.

## Work
- [x] Audit existing flushfile tests for data-plus-error, deferred errors, pushback preservation, output flush retry, and close-after-failure behavior.
- [x] Add a deterministic no-progress Reader regression in the existing grouped VM file-operator test section.
- [x] Assert bounded detection at 100 empty reads, io.ErrNoProgress propagation, unchanged operand, and no implicit close.
- [x] Keep the helper and regression adjacent to existing flushfile tests in vm/vm_test.go.
- [ ] Run gofmt, focused/full Go tests, Race, configured Fuzz, Vet, coverage, and inspect hosted CI.

## Implementation
Test commits: 8ad3ddb0febdb5dd1b5b253f26d24cd919f1f334 (initial placement), 7bb7f15f80ae98b552cf587a336c6410d0aa77ae (repair placement), 909fc04c141de6ac71e30a9efa04344200173bf5 (group test with file tests), c18f6b6815fc5db7b4552684951ae404fa6ed792 (final newline).

## Status
Regression coverage committed. No production change was needed because File.Flush already detects repeated empty reads and the operator preserves the operand on error. Runtime validation and hosted CI remain pending; no test pass is claimed.
