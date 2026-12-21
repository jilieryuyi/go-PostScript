# Increment 1693 — Readline to token at unterminated EOF

## Goal
Audit cross-operator EOF behavior when readline consumes the final unterminated line and closes its input file before a subsequent token operation.

## Scope
- Use the existing one-byte chunked terminal reader and a counting closer.
- Assert readline returns the complete final text with a false termination flag.
- Assert the file closes exactly once when EOF is observed.
- Assert a subsequent token attempt fails without mutating its operands or closing the underlying resource again.
- Keep tests consolidated in vm/vm_test.go.

## Acceptance
- [x] Regression case added beside existing VM file-stream tests.
- [ ] gofmt and focused test pass.
- [ ] Full Go test suite, race detector, configured fuzz jobs, Vet, and Lexer/Parser coverage gates pass.
- [ ] Hosted CI result reconciled; fix any evidenced failure.

## Status
Regression test committed; validation pending.