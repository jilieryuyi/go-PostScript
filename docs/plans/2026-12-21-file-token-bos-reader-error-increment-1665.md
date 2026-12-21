# Increment 1665 — BOS file-token non-EOF reader errors

## Goal
Verify that a non-EOF stream failure during BOS token decoding is propagated without corrupting the operand stack or prematurely closing the file.

## Scope
- Inject a deterministic reader error after a partial BOS object record.
- Assert error identity is preserved through VM execution.
- Assert the original file operand remains on the stack.
- Assert non-EOF errors do not close the file, and the deferred error remains observable.
- Reuse `vm/vm_test.go`.

## Implementation and validation
- [x] Add a small deterministic reader fixture beside existing VM test helpers.
- [x] Add an atomicity/lifecycle test for a partial BOS record followed by a sentinel read error.
- [x] Keep all tests in the existing VM test file.
- [ ] Run gofmt and targeted VM tests.
- [ ] Run full tests, race, configured fuzz jobs, Vet, and Lexer/Parser 100% coverage gates.
- [ ] Reconcile hosted CI and fix any evidenced failures.

## Progress
Implementation and plan committed directly to `main`. Hosted CI remains queued; local Go execution is unavailable in this GitHub-only editing session.
