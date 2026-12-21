# Increment 1603 — file stream operator deferred-error integration

## Goal
Verify that the deferred-error behavior added to object.File is correctly observed by higher-level PostScript file operators and that failed reads do not partially mutate destination strings or operand stacks.

## Scope
- Exercise readstring, readhexstring, and readline with readers that return data and a one-shot error together.
- Assert each operator returns the original deferred error.
- Assert the destination string and both operands remain unchanged on the error path.
- Keep all tests in the existing vm/vm_test.go.

## Acceptance
- [x] Add a shared test reader that returns data and a deferred error in the same Read call.
- [x] Cover readstring, readhexstring, and readline error propagation.
- [x] Assert destination and operand stack atomicity.
- [ ] Hosted CI: gofmt, full tests, race, fuzz targets, vet, and Lexer/Parser 100% statement coverage.
- [ ] Fix failures and re-run on latest main.

## Commits
- `fbacd27`: grouped VM integration regressions.
