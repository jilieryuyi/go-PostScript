# Increment 1663 — BOS comment-prefix EOF behavior

## Goal
Verify file-form `token` returns false and closes the file exactly once when whitespace/comments are the only remaining input before EOF.

## Scope
- Unterminated final comment after leading whitespace.
- LF, CR, and CRLF terminated comments ending at EOF.
- Assert false result, stack shape, and exactly-once close behavior.
- Keep tests in `vm/vm_test.go`.

## Implementation and validation
- [x] Add table-driven EOF cases for all four comment/line-ending forms.
- [x] Assert false result and single-element operand stack.
- [x] Assert file closure and exactly one underlying close call.
- [x] Reuse `vm/vm_test.go`; no new test file/helper.
- [ ] Run gofmt and targeted VM tests.
- [ ] Run full tests, race, configured fuzz jobs, Vet, and Lexer/Parser 100% coverage gates.
- [ ] Reconcile hosted CI; fix evidenced failures and continue development.

## Progress
Coverage and plan committed directly to `main`. Hosted CI remains queued; no local runner is available in this GitHub-only editing session.
