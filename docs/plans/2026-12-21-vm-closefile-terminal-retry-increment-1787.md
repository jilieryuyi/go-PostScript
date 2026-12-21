# Increment 1787 — VM closefile retry after terminal Close error

## Goal
Verify the VM operand-stack and resource lifecycle contract when File.Close reports an underlying close error after terminally releasing the resource.

## Scope
- Extend the existing TestCloseFileOperatorPropagatesCloseErrorAtomically in vm/vm_test.go.
- Assert the first closefile error leaves the file operand intact while the File is terminally closed.
- Retry closefile using the retained operand; assert idempotent Close succeeds, consumes the operand, and does not call the underlying closer again.
- Reuse existing vmCountingCloser and test; no new test file/helper.

## Progress
- [x] Reviewed operatorCloseFile and File.Close idempotency semantics.
- [x] Extended the existing closefile error regression to cover terminal retry and operand consumption.
- [ ] Run gofmt, focused/full tests, race, configured fuzz, Vet, and coverage gates.
- [ ] Monitor hosted CI and repair evidenced failures.

Status: regression coverage committed; validation pending.
Source commit: 59378d3b7c806c6e8e52f7cf6635624704d406c8.
