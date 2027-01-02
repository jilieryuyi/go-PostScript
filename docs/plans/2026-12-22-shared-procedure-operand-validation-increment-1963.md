# Increment 1963 — Shared procedure operand validation

## Finding
Control operators share requireProcedure, but it previously validated only Kind. An identity-bearing malformed ProcedureKind object with nil Children could pass operand validation and be consumed by if/ifelse/repeat/loop/stopped/for/forall.

## Changes
- Extend requireProcedure to reject identity-bearing procedure payloads without Children.
- Preserve compatibility for legacy no-Identity empty procedure objects and valid non-nil empty Children.
- Add a focused regression test in the existing vm/vm_test.go.

## Progress
- [x] Audit shared procedure operand validation.
- [x] Reject malformed identity-bearing procedure operands before control operator mutation.
- [x] Preserve both supported empty-procedure representations.
- [x] Keep regression in existing test file.
- [ ] gofmt and Go tests.
- [ ] Race, configured Fuzz, Vet, coverage, hosted CI.

Implementation committed to main; validation pending.
