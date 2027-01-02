# Increment 1642 — invalid file-token string encodings

## Goal
Verify malformed string encodings in file-form token input fail atomically.

## Regression cases
- Invalid hexadecimal digit: `<g0>`.
- Invalid hexadecimal digit after whitespace: `<a g>`.
- Parenthesized string ending immediately after a backslash.

The shared malformed-token test checks that the operator returns an error, preserves the original file operand, and closes the underlying file exactly once after EOF.

Unknown string escapes with a following character are intentionally not classified as invalid: PostScript ignores the backslash for otherwise unrecognized escapes.

## Validation
- [ ] Targeted VM test.
- [ ] Full Go test suite.
- [ ] gofmt and go vet.
- [ ] Race and configured fuzz/coverage CI jobs.
- [ ] Hosted GitHub Actions acceptance.

## Constraints
- Work directly on main.
- Reuse vm/vm_test.go and existing helpers.
- Avoid additional test files.
