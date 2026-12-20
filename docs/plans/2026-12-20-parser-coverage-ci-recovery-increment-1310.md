# Increment 1310 — Parser coverage execution and CI runner recovery

- Date: 2026-12-20
- Branch: main
- Workstream: PS-001 — Lexer and structural parser
- Status: investigation checkpoint; execution evidence pending

## Findings
- Current main HEAD: `7d951a933a59db8df114872fc3b06c851c579879`.
- Recent increments 1307–1309 already cover Type 6 attribute invariance, Resolver hit/miss and empty-string semantics, and source-level Resolver ordering in the existing `parser/parser_test.go`.
- Go CI run #3470 (`50579269657`) is pending. Its test job (`156068555693`) is queued and exposes no steps or logs.
- A local clone was attempted, but outbound DNS resolution for `github.com` failed. Therefore no local Go tests or coverage profile were produced.

## Tasks
- [x] Inspect existing Parser Type 6 coverage before choosing the next test increment.
- [x] Inspect the latest CI run and job state.
- [x] Record the local checkout/network limitation without claiming tests passed.
- [ ] Restore a runnable CI/local source environment.
- [ ] Run `go test ./...` and collect Parser/Lexer coverage profiles.
- [ ] Add targeted tests for measured uncovered branches, keeping tests in `parser/parser_test.go` and `lexer/lexer_test.go`.
- [ ] Run race, vet, fuzz, and full CI; fix demonstrated failures.

## Acceptance criteria
- A real runner executes tests and exposes logs/results.
- Parser/Lexer coverage gaps are measured rather than guessed.
- New cases remain grouped with their module tests.
- No validation item is marked complete without execution evidence.

## Validation honesty
This is a planning/diagnostic checkpoint only. No source code was changed and no test, race, vet, fuzz, or coverage run is claimed as passed.
