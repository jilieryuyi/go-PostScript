# Increment 708 — Parser concurrent Parse cache parity

Date: 2026-12-19
Branch: main
Status: Planned

## Objective
Validate the Parser's documented one-time Parse lifecycle under concurrent callers. The implementation uses sync.Once and caches both the Program and error; this contract currently lacks explicit concurrency-focused coverage.

## Planned work
- [x] Archive this incremental plan before implementation.
- [ ] Add a bounded concurrent success test: many goroutines call Parse on one Parser; all receive the same Program pointer and nil error.
- [ ] Add a concurrent failure test: all goroutines receive nil Program and the same cached error identity.
- [ ] Keep both cases in the existing parser/parser_test.go; do not add another test file.
- [ ] Update DEVELOPMENT_PLAN.md, DEVELOPMENT_STATUS.md, and DEVELOPMENT_LOG.md with completion and validation state.
- [ ] Run gofmt, focused Parser tests, go test ./..., race tests, vet, and independent Lexer / Parser coverage when an executable Go environment is available. Record only observed output; CI failures do not block subsequent increments.

## Scope and constraints
Test-only increment. No production changes. Use bounded goroutine counts and channels / WaitGroup to avoid timing assumptions. Do not claim tests passed unless commands actually execute successfully.
