# Increment 1679 — Deferred read error after a complete BOS token

Date: 2026-12-21
Branch: `main`
Base: `067a4cfae16d427e23146930cc19875c46dcc1eb`

## Goal
Cover the stream boundary where a complete BOS object is returned successfully but the same underlying read also reports a deferred non-EOF error. The next `token` request must surface that error atomically and preserve the open file for subsequent retries.

## Scope
- Add one focused case beside the existing BOS read-error tests in `vm/vm_test.go`.
- Reuse `vmFailAfterBytesReader` and `vmCountingCloser`.
- Verify BOS `[42]` is delivered first, then two successive `token` calls report the deferred error without changing operands or closing the file.

## Checklist
- [x] Assert complete BOS token is delivered before deferred error.
- [x] Assert first and repeated subsequent token attempts propagate the same reader error atomically.
- [x] Assert file remains open and underlying closer is not called.
- [ ] Run gofmt and focused VM tests.
- [ ] Run full tests, race, configured fuzz jobs, Vet, and Lexer/Parser coverage gates through hosted CI.
- [ ] Reconcile CI results and fix evidenced failures.

## Guardrails
- Do not claim tests passed without runner evidence.
- Keep related file-token tests in the existing VM test file.
