# Increment 1060 — ResolverPanicError nil-receiver coverage

## Objective
Close the single uncovered Parser statement reported by Go CI coverage: the defensive nil-receiver branch in `(*ResolverPanicError).Error()`.

## Scope
- Add a focused assertion to the existing consolidated `parser/parser_test.go`.
- Verify calling Error on a nil `*ResolverPanicError` returns the documented stable sentinel string.
- No new test file and no production change.

## Acceptance criteria
- [ ] Nil receiver branch is exercised with an exact message assertion.
- [ ] Parser coverage profile reaches 100% statement coverage.
- [ ] gofmt and focused/full tests, race, fuzz, vet are run when possible.
- [ ] Inspect CI formatting, coverage, race and job logs; record exact results.
- [ ] Incrementally update plan, status, and log.
