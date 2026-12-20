# Increment 1279 — context stack replacement error expectation

Date: 2026-12-20
Branch: `main`

## Evidence
- `TestExecuteRestoresReplacedContextStackIdentities` replaces one of the context-owned OperandStack, DictionaryStack, or ExecutionStack pointers inside an operator callback.
- `executeOperator` explicitly detects this as `contextStackChanged` and returns `vm: operator replaced an execution context stack`. The callback does not mutate Interpreter configuration fields (`i.Context`, `i.Operators`, `i.ExecutionStack`, guard, or context identity), so `vm: operator modified interpreter configuration` is not the correct expectation.
- The test's existing expected error is inconsistent with the implementation's separate integrity categories. This is a test-only correction; keep the runtime error taxonomy unchanged.

## Tasks
- [x] Archive plan before test edit.
- [x] Update the existing table-driven VM test to expect the context-stack replacement error.
- [x] Preserve assertions that all original stack identities are restored and interpreter reuse succeeds.
- [ ] Validate via CI; queued/cancelled runs do not count as passing.


## Implementation
- Test commit: `cc2d4b3b0b7ac016e2a9564a8e391c30d3875a6e`.
- Only the existing `TestExecuteRestoresReplacedContextStackIdentities` expected error text was corrected; identity restoration and reuse assertions remain intact.
- CI validation pending.
