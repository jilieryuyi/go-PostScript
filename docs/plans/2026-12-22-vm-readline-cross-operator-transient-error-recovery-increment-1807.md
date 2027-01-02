# Increment 1807 — readline transient-error recovery across operators

## Goal
Verify that a transient I/O error during readline CR lookahead leaves the stream and operands recoverable by a different file-reading operator.

## Scope
- Extend the existing \`vm/vm_test.go\` file.
- Inject a one-shot reader error after the line's CR, during CR lookahead.
- Assert readline preserves the operand stack and destination string on error.
- Retry with token and assert the next complete token is returned without losing bytes.
- Assert the file remains open and its closer is not called.
- No production change unless a reproducible defect is exposed.

## Progress
- [x] Audited existing readline deferred-CR error recovery coverage.
- [x] Added cross-operator recovery coverage: readline error followed by token.
- [x] Reused the existing VM test file; no new test file.
- [ ] Run gofmt and focused/full Go tests.
- [ ] Run Race, configured Fuzz, Vet, and lexer/parser coverage gates.
- [ ] Monitor hosted CI and remediate evidenced failures.

Status: regression test committed; validation pending.
