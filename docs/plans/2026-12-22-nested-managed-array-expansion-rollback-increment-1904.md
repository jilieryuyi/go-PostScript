# Increment 1904 — Nested managed-array expansion rollback

## Goal
Strengthen VM execution-stack boundary coverage for a managed executable array nested inside an explicitly executed managed array. Verify an expansion overflow is atomic and does not leak or replace caller-owned execution state.

## Scope
- Reuse the existing `vm/vm_test.go`.
- Schedule a literal outer managed array whose contents include an executable nested managed array and an explicit `exec`.
- Force the nested array's complete batch expansion to exceed the remaining execution-stack capacity.
- Verify the original nested executable array is restored to the operand stack, the interpreter execution backing storage is cleared, the caller-owned ExecutionStack attachment and contents are preserved, and the guard releases.
- Reuse the same interpreter after the failure.

## Implementation
- [x] Added `TestExecuteNestedManagedArrayExpansionOverflowRestoresOperandAndCallerStack`.
- [x] Verified nested managed-array identity and executability survive overflow rollback.
- [x] Verified caller-owned execution-stack attachment/content, cleared interpreter backing slots, guard release, and subsequent interpreter reuse.
- [x] Reused existing `vm/vm_test.go`; no production code change or additional test file.
- [ ] gofmt and focused VM regression test.
- [ ] Full Go tests, Race, configured Fuzz, Vet, and coverage gates.
- [ ] Hosted CI completion and failure remediation.

## Progress
- Implementation: 100%.
- Validation: pending; no local Go execution is claimed.
- Test commit: `d4cc8f9c46c3e829345eb716b9669aff49ebb77a`.
