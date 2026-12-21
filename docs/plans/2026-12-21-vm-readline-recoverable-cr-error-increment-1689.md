# Increment 1689 — Recover readline after deferred CR lookahead errors

Date: 2026-12-21
Branch: `main`
Base: `dcf07535128b2039c950f8c84bdaa41ccd8e7e2c`

## Goal
Prove that a one-shot non-EOF reader error surfaced during CR lookahead does not poison the file stream: the next readline can continue from the following byte and complete the next line.

## Scope
- Add a small one-shot-error reader fixture in the existing VM test file.
- Exercise a CR lookahead error after the preceding line byte and CR have been delivered.
- Verify first-call operand atomicity and open-file lifecycle.
- Retry readline and verify the following line is returned with its terminator flag.
- Keep all VM tests consolidated in `vm/vm_test.go`.

## Checklist
- [x] Add a recoverable deferred-error reader fixture.
- [x] Add regression for retrying readline after the deferred CR lookahead error.
- [x] Assert operands unchanged on the first error and successful next-line result on retry.
- [x] Correct CR/LF byte fixture to use actual control bytes.
- [ ] Run gofmt and focused VM tests.
- [ ] Run full tests, race, configured fuzz jobs, Vet, and Lexer/Parser coverage gates.
- [ ] Reconcile hosted CI and repair evidenced failures.

## Guardrails
- Do not discard bytes following the one-shot error.
- Do not close the file for a recoverable non-EOF error.
- A failed operator call must preserve its operand stack.
