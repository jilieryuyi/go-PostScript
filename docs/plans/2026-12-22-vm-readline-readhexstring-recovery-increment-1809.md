# Increment 1809 — repair cross-operator test and cover readhexstring recovery

## Goal
Repair a compile-time issue in the preceding cross-operator regression and extend the same coverage to hexadecimal string reads.

## Scope
- Remove an unused local string/object from the Increment 1808 test that was not part of the operand stack.
- Extend the existing table-driven test to cover \`readhexstring\` after readline fails during CR lookahead.
- Keep all cases in \`vm/vm_test.go\`; do not add a separate test file.
- Preserve checks for operand atomicity, exact bytes, completion flags, and file lifecycle.

## Progress
- [x] Inspected Increment 1808 source and identified an unused local variable that would fail Go compilation.
- [x] Removed the unused local and generalized the table-driven test inputs.
- [x] Added \`readhexstring\` recovery coverage for the next hexadecimal byte.
- [ ] Run gofmt and focused/full Go tests.
- [ ] Run Race, configured Fuzz, Vet, and lexer/parser coverage gates.
- [ ] Monitor hosted CI and remediate evidenced failures.

Status: source correction and regression coverage committed; validation pending.
