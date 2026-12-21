# Increment 1682 — Deferred reader errors after short-read BOS

Date: 2026-12-21
Branch: `main`
Base: `7e4a1c95d0e1d8e2b341b735a67a07bdd62adbfb`

## Goal
Verify that a non-EOF reader error returned together with the final short-read bytes is deferred until complete BOS and following ASCII tokens have been delivered. A trailing whitespace delimiter ensures the ASCII name is complete before the deferred error is observed.

## Scope
- Extend the existing `vmChunkedTerminalReader` helper with an optional terminal error; preserve EOF as the default.
- Cover BOS encodings 128–131, normal and extended headers, and one-/three-byte chunks (16 cases).
- Verify the BOS array and following literal name remain intact.
- Verify the next token attempt returns the original reader error without consuming the file operand or closing the file.

## Checklist
- [x] Extend the existing helper without adding another test helper or test file.
- [x] Add the 16-case table-driven regression test in `vm/vm_test.go`, with a trailing whitespace delimiter before the terminal error.
- [x] Assert deferred error timing, operand-stack atomicity, and exactly-zero close calls.
- [ ] Run gofmt and focused VM tests.
- [ ] Run full tests, race, configured fuzz jobs, Vet, and Lexer/Parser coverage gates through hosted CI.
- [ ] Reconcile hosted CI results and repair any evidenced failures.

## Guardrails
- Keep related file-token tests together in `vm/vm_test.go`.
- Do not report test success without execution evidence.
- A queued CI run does not block further development.
