# Increment 1639 — file token nested composite boundaries

## Goal
Validate that file-form token scanning stops at the end of one nested composite/string object and preserves the next source byte.

## Regression coverage
- Nested array.
- Procedure containing an escaped nested string and an array.
- Nested dictionary containing an array.
- String containing escaped parentheses.
- Hex string.
- Each case is followed immediately by a sentinel byte, which must remain unread after token returns.

## Validation
- [ ] Targeted VM test.
- [ ] Full Go test suite.
- [ ] gofmt and go vet.
- [ ] Race and configured fuzz/coverage CI jobs.
- [ ] Hosted GitHub Actions acceptance.

## Constraints
- Work directly on main.
- Reuse vm/vm_test.go and existing helpers.
- Avoid new test files and redundant helpers.
