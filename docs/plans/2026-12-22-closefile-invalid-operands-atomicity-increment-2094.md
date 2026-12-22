# Increment 2094 — closefile invalid operand atomicity

## Scope
Verify that closefile rejects wrong-kind and malformed file operands before mutating the operand stack or touching any live host resource.

## Changes
- Add a table-driven regression to the existing `vm/vm_test.go` for a non-file operand and a typed-nil `*object.File` payload.
- Keep a live file with a counting closer below the invalid operand as a sentinel; assert the complete stack is unchanged, the live file remains open, and the closer is not invoked.
- Reuse the existing VM test file and `vmCountingCloser`; no new test file and no production change unless the regression exposes a defect.

## Validation
- [x] Regression plan archived before implementation.
- [ ] Run gofmt, focused/full Go tests, Race, configured Fuzz, Vet, and coverage.
- [ ] Inspect hosted CI; repair evidenced failures and continue development while runs are queued.

## Status
Plan recorded; implementation and runtime/CI validation pending.
