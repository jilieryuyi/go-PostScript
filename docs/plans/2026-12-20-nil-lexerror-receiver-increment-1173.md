# Increment 1173 — nil LexError receiver safety

## Goal
Make the exported Lexer error type safe to format through a nil pointer receiver, matching the defensive behavior already provided by Parser.SyntaxError and ResolverPanicError.

## Planned work
- [ ] Add a nil guard to `(*LexError).Error`, returning the stable diagnostic `lexer: <nil>`.
- [ ] Add a regression assertion in the existing `lexer/lexer_test.go`; do not create a new test file.
- [ ] Run gofmt and focused Lexer tests if a local Go runtime is available.
- [ ] Verify the automatic Go CI triggered by the Go source/test change; inspect jobs, logs, artifacts, race, fuzz, vet, and coverage.
- [ ] Update the development plan, status, and log with actual outcomes; do not claim unexecuted validation.
## Acceptance criteria
- Existing non-nil LexError formatting remains unchanged.
- Calling Error on a nil *LexError returns `lexer: <nil>` without panic.
- Parser/Lexer tests remain grouped in their current module files.
- CI status is reported from the actual GitHub Actions run.
## Status
In progress — plan archived before implementation.
