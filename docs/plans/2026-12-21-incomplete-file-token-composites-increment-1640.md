# Increment 1640 — incomplete file-token composite failures

## Goal
Ensure EOF in incomplete composite/string objects reports an error while preserving operand-stack state and honoring file-close semantics.

## Regression cases
- Unterminated array.
- Unterminated procedure.
- Unterminated parenthesized string.
- Unterminated dictionary.
- Unterminated hexadecimal string.

Every case must leave the original file object on the operand stack and close its underlying closer exactly once when EOF is observed.

## Validation
- [ ] Targeted VM test.
- [ ] Full Go test suite.
- [ ] gofmt and go vet.
- [ ] Race and configured fuzz/coverage CI jobs.
- [ ] Hosted GitHub Actions acceptance.

## Constraints
- Work directly on main.
- Reuse vm/vm_test.go and vmCountingCloser.
- Avoid redundant test files and helpers.
