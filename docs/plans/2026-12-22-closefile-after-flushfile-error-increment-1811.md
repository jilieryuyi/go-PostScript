# Increment 1811 — closefile after failed flushfile on deferred input

## Goal
Exercise the PostScript operator sequence \`flushfile\` failure followed by \`closefile\`, while the File wrapper still owns a pushed-back byte and a deferred reader error.

## Scope
- Reuse the existing \`vm/vm_test.go\` stream-operator tests.
- Arrange a reader that returns a byte and a non-EOF error together, deliver the byte, then unread it.
- Verify \`flushfile\` reports the deferred error without consuming the file operand, closing the resource, or discarding wrapper state.
- Verify \`closefile\` can then finalize the same file, consume its operand, and close the underlying resource exactly once.
- No production change unless a concrete defect is reproduced.

## Progress
- [x] Audited existing flushfile pushback/deferred-error coverage and closefile deferred-error coverage.
- [x] Added the cross-operator sequence in one regression test.
- [x] Asserted failed flushfile atomicity and subsequent closefile cleanup/idempotence.
- [x] Reused \`vm/vm_test.go\`; no new test file.
- [ ] Run gofmt and focused/full Go tests.
- [ ] Run Race, configured Fuzz, Vet, and lexer/parser coverage gates.
- [ ] Monitor hosted CI and remediate evidenced failures.

Status: regression committed; validation pending.
