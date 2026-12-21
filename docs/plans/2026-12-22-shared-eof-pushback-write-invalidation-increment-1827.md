# Increment 1827 — Preserve pushback while clearing shared deferred EOF

## Goal
Verify that a successful write to a shared ReadWrite file clears deferred EOF without losing a byte previously pushed back with UnreadByte.

## Scope
- Add one cross-operation regression to the existing `object/object_test.go`.
- Have the reader return its last byte together with EOF, push that byte back, successfully append another byte, and verify both bytes remain readable in order.
- Assert `BytesAvailable` includes both wrapper pushback and newly appended underlying data.
- No production change or additional test file unless the regression exposes a defect.

## Progress
- [x] Add `TestReadWriteFilePreservesPushbackWhenSuccessfulWriteClearsDeferredEOF`.
- [ ] Run gofmt and focused/full Go tests.
- [ ] Run race, configured fuzz, vet, and Lexer/Parser coverage gates.
- [ ] Inspect hosted CI results and repair evidenced failures.

Status: regression implementation committed; execution and CI validation pending.
