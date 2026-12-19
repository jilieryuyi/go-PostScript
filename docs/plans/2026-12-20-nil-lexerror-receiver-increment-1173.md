# Increment 1173 — nil LexError receiver safety

## Completed
- [x] Added a nil guard to `(*LexError).Error`, returning `lexer: <nil>`; non-nil formatting is unchanged.
- [x] Added a nil-receiver regression assertion to the existing `lexer/lexer_test.go`; no test file was added.
- [x] Confirmed the repository still has exactly one Lexer test file and one Parser test file.
- [x] Confirmed the source and regression test are present on `main`.

## Validation
- [ ] Local gofmt and Go tests were not run: the working container has Go 1.23.2 but no repository checkout; the GitHub source connector provides read/write access, not a local checkout.
- [ ] Automatic Go CI run `50545815023` was created for commit `f2077cdf89f5e59289e81f3175495fbd80d69224`, but remains Pending with zero jobs and zero artifacts.
- [ ] Race, Fuzz, Vet, and 100.0% Lexer/Parser coverage remain unverified until CI actually executes.
- [ ] Recheck CI jobs/logs/artifacts after runner allocation.

## Status
Implementation committed; runtime validation pending. No test pass or coverage result is claimed.
