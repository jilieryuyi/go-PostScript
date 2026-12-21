# Increment 1683 — Repeated token attempts after deferred reader errors

Date: 2026-12-21
Branch: `main`
Base: `970fa233bb575d93dcaab11f4b80f4c684b1b122`

## Goal
Ensure a persistent non-EOF reader failure remains observable across repeated `token` attempts and never mutates the operand stack or closes the input file.

## Scope
- Extend the existing 16-case short-read BOS/deferred-error regression in `vm/vm_test.go`.
- Retry `token` after the first deferred error.
- Assert the same underlying error is propagated again, the original file operand remains untouched, and the file stays open with zero closer calls.

## Checklist
- [x] Add a second token attempt after the deferred reader error.
- [x] Assert repeated error identity via `errors.Is`.
- [x] Assert operand-stack atomicity and open-file lifecycle on both attempts.
- [ ] Run gofmt and focused VM tests.
- [ ] Run full tests, race, configured fuzz jobs, Vet, and Lexer/Parser coverage gates through hosted CI.
- [ ] Reconcile CI results and fix evidenced failures.

## Guardrails
- Reuse the existing table-driven test in `vm/vm_test.go`.
- Do not add another test file.
- Do not report tests as passing without execution evidence.
