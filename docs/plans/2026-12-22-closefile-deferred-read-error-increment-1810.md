# Increment 1810 — closefile with a deferred input error

## Goal
Verify that the PostScript \`closefile\` operator reliably finalizes an input file even when the wrapped reader has a deferred non-EOF error.

## Scope
- Reuse the existing \`vm/vm_test.go\` close/stream test section.
- Construct a reader that returns one byte together with an error; the File wrapper must deliver the byte and retain the error for the next read.
- Execute \`closefile\` while that error is still deferred and verify successful operand consumption, terminal file state, and exactly-once host close.
- Avoid production changes unless the regression exposes a concrete defect.

## Progress
- [x] Audited existing direct File.Close and closefile error-path coverage.
- [x] Added an operator-level regression for closefile with a deferred reader error.
- [x] Asserted byte delivery, successful closefile, operand consumption, terminal state, and idempotent close.
- [x] Reused \`vm/vm_test.go\`; no new test file.
- [ ] Run gofmt and focused/full Go tests.
- [ ] Run Race, configured Fuzz, Vet, and lexer/parser coverage gates.
- [ ] Monitor hosted CI and remediate evidenced failures.

Status: regression committed; validation pending.
