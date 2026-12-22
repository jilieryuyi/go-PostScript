# Increment 2150 — Reader EOF flags, nil execution stack, and nested budget isolation

Date: 2026-12-22
Target: `main`

## Reported regressions
- `TestStringReadersRecoverAfterDataAndErrorFromSameRead/readhexstring`: odd final hex nibble padded at EOF was incorrectly reported as a completely filled destination.
- `TestExecutionStackNilReceiverOperations`: nil receiver Pop returned a generic nil-stack error instead of `ErrStackUnderflow`.
- `TestExecuteNestedBudgetExhaustionIsolatedAcrossThreeContexts`: a nested Execute budget failure handled by a parent callback still charged the middle and outer contexts.

## Changes
- [x] Track `readhexstring` completion only when a complete high/low nibble pair fills the requested destination. EOF padding still emits the final byte but keeps the completion flag false.
- [x] Make nil `ExecutionStack.Pop` follow the empty-stack contract and return `ErrStackUnderflow`.
- [x] Add a registry-scoped budget-failure generation signal. Execute records nested budget exhaustion; enclosing operator dispatches that synchronously handle it restore their own pre-dispatch step count, while the exhausted context retains its consumed steps.
- [x] Reuse existing cases in `vm/vm_test.go`; no new test file.
- [ ] Run focused VM tests and full `go test ./... -count=1 -v -timeout 10s` in a local Go environment.
- [x] Ignore CI results as requested.

## Commits
- `62a614af75443f00fa30ed35bd860868b704211a` — nil execution stack Pop contract.
- `a2af14cb6446609fe8b32ee79e1135b4580a4355` — readhexstring partial-fill flag.
- `613afa615f91dd2a14d534c1deac29ed6a8eb30c` — nested budget failure generation tracking.
- `2cff0b4b9e78d6e3382832f119cec236f8d1b7f2` — enclosing step isolation.
- `67638f26fbf8fd52211571b73f220eae1bf9e8d2` — align callback step validation with handled nested budget exhaustion.

## Status
Code changes committed, including the nested-budget validation follow-up; runtime verification pending because remote GitHub editing does not execute Go tests.
