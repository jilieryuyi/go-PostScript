# Increment 1641 — mismatched file-token closing delimiters

## Goal
Guard against malformed composite delimiters being accepted as successful file tokens.

## Regression cases
- Array opened with '[' but closed with ')'.
- Procedure opened with '{' but closed with ']'.
- Dictionary opened with '<<' but closed with ']'.

The shared failure test asserts that each malformed token returns an error, leaves the original file object on the operand stack, and closes the file exactly once after EOF.

## Validation
- [ ] Targeted VM test.
- [ ] Full Go test suite.
- [ ] gofmt and go vet.
- [ ] Race and configured fuzz/coverage CI jobs.
- [ ] Hosted GitHub Actions acceptance.

## Constraints
- Work directly on main.
- Keep related cases in vm/vm_test.go.
- Do not add redundant test files or helpers.
