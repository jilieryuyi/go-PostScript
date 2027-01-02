# Increment 1686 — Pushback byte before deferred EOF

Date: 2026-12-21
Branch: `main`
Base: `58ab4a598196a7289dc7930c403aea668a58863a`

## Goal
Verify that a byte pushed back by `UnreadByte` is delivered before a deferred EOF, and that the VM observes EOF and closes the input only after consuming that byte.

## Scope
- Prefetch a final data chunk from a reader that returns data together with EOF.
- Push back the last byte while the EOF remains deferred.
- Consume the pushed-back byte through the VM `read` operator.
- Verify the following VM read reports EOF and closes the file exactly once.

## Checklist
- [x] Add the regression case to the existing VM test suite.
- [x] Assert byte ordering, success/EOF stack results, and close lifecycle.
- [x] Reuse `vm/vm_test.go`; no new test file.
- [ ] Run gofmt and focused VM tests.
- [ ] Run full tests, race, configured fuzz jobs, Vet, and Lexer/Parser coverage gates.
- [ ] Reconcile hosted CI and repair evidenced failures.

## Guardrails
- A pushed-back byte must not discard or overtake a deferred terminal error.
- Preserve existing VM EOF-close behavior.
- Do not mark test gates complete without execution evidence.
