# Increment 1648 — truncated BOS file-token error atomicity

## Goal
Exercise file-form `token` failure paths for incomplete Binary Object Sequence framing and ensure the operand stack is not partially replaced.

## Scope
- Truncated normal BOS header.
- Complete normal header declaring one record with a truncated record payload.
- Preserve the original file operand on error and verify EOF closes the file exactly once.
- Keep all VM token cases consolidated in vm/vm_test.go.

## Implementation and validation
- [x] Add truncated-header and truncated-record regression cases.
- [x] Assert an error is returned without changing the operand stack.
- [x] Assert EOF closes the file exactly once.
- [x] Reuse vm/vm_test.go; no new test file/helper.
- [ ] Run gofmt and targeted VM tests.
- [ ] Run full tests, race, configured fuzz jobs, Vet, and Lexer/Parser 100% coverage gates.
- [ ] Reconcile hosted CI and fix evidenced failures without stopping development.

## Progress
Focused malformed-BOS file-token tests committed directly to main; hosted validation pending.
