# Increment 1688 — Readline capacity and CR lookahead errors

Date: 2026-12-21
Branch: `main`
Base: `30920adf9cc2b1293d92b131b7b5a397f8459c22`

## Goal
Cover readline's string-capacity boundary and ensure a deferred non-EOF reader error encountered during CR lookahead is propagated without corrupting operands or closing the file.

## Scope
- Verify a target string that fills before LF reports rangecheck without consuming the terminator or mutating operands.
- Verify CR lookahead propagates a deferred reader error.
- Retry after the error and assert the same error remains observable, operands remain unchanged, and the file remains open.
- Correct escaped line-ending test data from the prior increment so tests exercise actual LF/CR bytes.

## Checklist
- [x] Add capacity and CR-lookahead error regressions to `vm/vm_test.go`.
- [x] Correct LF/CR test source literals in the deferred-EOF table.
- [x] Keep tests in the existing VM test file.
- [ ] Run gofmt and focused VM tests.
- [ ] Run full tests, race, configured fuzz jobs, Vet, and Lexer/Parser coverage gates.
- [ ] Reconcile hosted CI and repair evidenced failures.

## Guardrails
- A rangecheck must not consume the line terminator or mutate stack operands.
- Deferred non-EOF errors must remain observable across retries.
- Do not close the file on reader errors.
