# Increment 1356 — VM OperandStack Peek boundary regression tests

Date: 2026-12-20
Branch: `main`

## Starting evidence
- Source-validation run `50587502137` for source revision `e095a4846faa18d2265f2965dac846d322b87d4a` remains `queued`; its `test` job is also queued with no steps/logs.
- The existing `vm/vm_test.go` already groups VM tests and has no dedicated test file split.
- Existing OperandStack boundary test covers `Peek(0)` but not negative depth, depth equal to stack length, or empty-stack Peek.

## Plan

| Item | Work | Status |
|---|---|---|
| 1356.1 | Recheck and record the stalled CI run | [x] Complete |
| 1356.2 | Add negative, equal-to-length, and empty-stack Peek assertions to existing `vm/vm_test.go` | [ ] Pending |
| 1356.3 | Confirm failed Peek calls do not mutate stack length or top value | [ ] Pending |
| 1356.4 | Run focused VM tests and full Go test suite | [ ] Pending — execution environment not yet available |
| 1356.5 | Inspect new GitHub Actions run and fix any reproducible failure | [ ] Pending |
| 1356.6 | Run/verify race, vet, formatting, fuzz and Lexer/Parser coverage gates | [ ] Pending |

## Guardrails
- Stay on `main`.
- Keep VM tests in `vm/vm_test.go`; do not create another test file.
- Do not mark tests passed without an actual test result.
- A queued Actions run is not a pass or a failure.
