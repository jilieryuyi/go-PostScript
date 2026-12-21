# Increment 2024 — Zero-capacity, singleton, and nil-context boundaries

## Scope
Exercise index and roll at empty-capacity and single-data-element boundaries, and lock down their defensive behavior for nil execution contexts and nil operand stacks.

## Cases
- `index` and `roll` invoked against zero-capacity operand stacks return `ErrStackUnderflow` without changing stack depth or limit.
- `index` duplicates the only available data object when its index is zero.
- `roll` with a single data object and count one consumes both control operands and leaves the data object unchanged, regardless of shift.
- Direct calls to both operators reject nil execution contexts and contexts with nil operand stacks.

## Acceptance criteria
- Empty-capacity failures are typed as `ErrStackUnderflow` and preserve the zero-capacity state.
- Singleton success paths produce exact expected operand stacks.
- Nil inputs return errors rather than panic.
- Tests remain grouped in `vm/vm_test.go`; no production change or additional test file.

## Validation
- [ ] gofmt
- [ ] Focused and full Go tests
- [ ] Race detector
- [ ] Configured fuzz jobs
- [ ] Vet and coverage
- [ ] Hosted CI terminal result

## Status
Regression tests committed; validation pending. Local Go execution is unavailable in this workflow.
