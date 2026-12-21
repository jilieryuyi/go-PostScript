# Increment 1585 — delegated operator helper context-safety audit

## Scope
Audit standard VM operators implemented as thin wrappers around shared helpers. Verify direct invocation safety, not only registry invocation (the registry itself rejects nil contexts and missing operand stacks before dispatch).

## Operator groups
- Numeric binary: add, sub, mul
- Boolean/bitwise binary: and, or, xor
- Relational: lt, le, gt, ge
- Binary numeric math: atan, exp
- Unary numeric: neg, abs, truncate
- Integer division: idiv, mod
- Access mode: readonly, executeonly, noaccess
- Unary boolean: not

## Result
All delegated helpers validate the execution context and operand stack before accessing operands. No production defect was established, so no speculative source change was made.

## Tests
Added `TestDelegatedOperatorHelpersRejectIncompleteContexts` to existing `vm/vm_test.go`. The table invokes the registered operator function directly with a nil context and with a context lacking an operand stack. No new test file was created.

## Validation
- [ ] Targeted and full Go tests.
- [ ] Race detector, Lexer/Parser 100% statement coverage, three fuzz jobs, and Vet.
- [ ] Hosted CI for the final source SHA.
