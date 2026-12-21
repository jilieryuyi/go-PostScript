# Increment 1812 — retry closefile after combined cleanup errors

## Goal
Verify the closefile operator's retry semantics when both the writer flush and underlying host Close fail during the same terminal cleanup attempt.

## Scope
- Extend the existing \`TestCloseFileOperatorPreservesFlushAndCloseErrors\` in \`vm/vm_test.go\`.
- Preserve the first-attempt assertions: both errors are observable, the file reaches terminal closed state, and the operand remains on the stack.
- Retry \`closefile\` against the already-closed File; it should succeed and consume the retained operand without repeating Flush or host Close.
- Keep the existing test file and avoid production changes unless a defect is reproduced.

## Progress
- [x] Audited existing closefile tests for single-error retry and combined flush/close failure.
- [x] Extended the combined-error regression to retry closefile and assert operand consumption.
- [x] Asserted flush and host Close each remain exactly-once across retry.
- [x] Reused \`vm/vm_test.go\`; no new test file.
- [ ] Run gofmt and focused/full Go tests.
- [ ] Run Race, configured Fuzz, Vet, and lexer/parser coverage gates.
- [ ] Monitor hosted CI and remediate evidenced failures.

Status: regression committed; validation pending.
