# Increment 2015 — Integer copy stack-capacity preflight

## Scope
Verify integer-count `copy` accounts for the count operand being consumed before duplicating the requested values, and rejects insufficient capacity atomically.

## Cases
- One value duplicated when the operand stack is otherwise full; consuming the count makes exactly one slot available.
- Multiple values duplicated when the remaining capacity exactly fits all copies.
- Insufficient remaining capacity returns `ErrStackOverflow` without consuming the count or changing any operand.

## Acceptance criteria
- Successful boundary cases produce the exact expected stack.
- The rejected case returns `ErrStackOverflow` and preserves the complete pre-call operand stack.
- Tests remain grouped in `vm/vm_test.go`; no additional test file.
- No production change unless a regression test exposes a defect.

## Validation
- [ ] gofmt
- [ ] Focused and full Go tests
- [ ] Race detector
- [ ] Configured fuzz jobs
- [ ] Vet and coverage
- [ ] Hosted CI terminal result

## Status
Regression tests committed; validation pending. Local Go execution is unavailable in this workflow.
