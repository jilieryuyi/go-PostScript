# Increment 1638 — token comment line endings and EOF

## Goal
Exercise file-form token scanning across PostScript comment terminators and end-of-file.

## Regression coverage
- LF comment terminator followed by an integer token.
- Bare CR comment terminator followed by an integer token.
- CRLF comment terminator followed by an integer token.
- Confirm the token operator leaves the byte after the token's consumed delimiter available.
- A trailing comment ending at EOF returns false and closes the file exactly once.

## Validation
- [ ] Targeted VM test.
- [ ] Full Go test suite.
- [ ] gofmt and go vet.
- [ ] Race and configured fuzz/coverage CI jobs.
- [ ] Hosted GitHub Actions acceptance.

## Constraints
- Work directly on main.
- Reuse vm/vm_test.go and vmCountingCloser.
- Do not add separate test files or redundant helpers.
