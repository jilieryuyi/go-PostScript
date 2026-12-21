# Increment 1808 — readline transient-error recovery through read operators

## Goal
Verify that file-reading operators can continue from the stream after readline returns a transient CR-lookahead I/O error.

## Scope
- Extend the existing \`vm/vm_test.go\` file only.
- Reuse the one-shot recovering reader and inject an error after the CR byte.
- Cover both \`read\` and \`readstring\` as subsequent operations.
- Assert readline leaves operands unchanged, the file stays open, and each reader obtains the exact next byte sequence.
- Avoid duplicating existing bare-CR pushback and bytesavailable tests.

## Progress
- [x] Audited existing CR pushback, bytesavailable, readline recovery, and token interoperation tests.
- [x] Added read/readstring cross-operator recovery cases after a transient readline error.
- [x] Kept tests in \`vm/vm_test.go\`; no additional test file.
- [ ] Run gofmt and focused/full Go tests.
- [ ] Run Race, configured Fuzz, Vet, and lexer/parser coverage gates.
- [ ] Monitor hosted CI and remediate evidenced failures.

Status: regression coverage committed; validation pending.
