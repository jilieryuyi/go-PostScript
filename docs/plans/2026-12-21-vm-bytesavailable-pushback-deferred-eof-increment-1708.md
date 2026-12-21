# Increment 1708 — bytesavailable with pushback and deferred EOF

## Goal
Exercise the interaction between bytesavailable, a wrapper-level pushed-back byte, and a deferred EOF in the VM read path.

## Scope
- Extend the existing TestReadOperatorConsumesPushbackBeforeDeferredEOF regression in vm/vm_test.go.
- After a data-plus-EOF read and UnreadByte, query bytesavailable before the VM consumes the pushed-back byte.
- Expect exactly one available byte and verify the query neither closes the file nor triggers its closer.
- Then read the pushed-back byte and observe EOF on the next read, preserving existing lifecycle assertions.
- Keep related coverage together; do not create another test source file.

## Acceptance
- [x] Add bytesavailable query between UnreadByte and VM read.
- [x] Assert the query reports one byte and leaves the file open.
- [x] Preserve assertions for pushed-back byte delivery and subsequent EOF close.
- [ ] gofmt and focused tests pass.
- [ ] Full Go tests, race, configured fuzz, Vet, and Lexer/Parser acceptance pass.
- [ ] Hosted CI reconciled; fix any evidenced failures.

## Status
Regression extended and committed; validation pending.
