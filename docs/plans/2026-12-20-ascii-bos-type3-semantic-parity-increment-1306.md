# Increment 1306 — ASCII/BOS Type 3 semantic parity

- Date: 2026-12-20
- Branch: main
- Workstream: PS-002 — Resolver and name semantics
- Status: implementation committed; validation pending

## Scope
Compare the AST semantics of equivalent ASCII encoded-name tokens and BOS Type 3 system-name records, ensuring representation differences do not alter literal/executable behavior.

## Tasks
- [x] Parse equivalent literal and executable names through the ASCII source path.
- [x] Parse equivalent Type 3 BOS records through the BOS source path.
- [x] Compare AST node kind, token kind, resolved value, and executable state.
- [x] Assert explicit expected literal and executable semantics.
- [x] Keep tests grouped in parser/parser_test.go.
- [ ] Run gofmt and focused Parser tests.
- [ ] Run full tests, race, vet, fuzz, and lexer/parser coverage.
- [ ] Confirm GitHub Actions execution and repair demonstrated failures.

## Validation honesty
No local Go execution is available through the repository connector. No tests or coverage are marked passed until an actual runner executes them.

## Acceptance criteria
- Both representations resolve to the same canonical names.
- Literal ASCII and BOS names remain LiteralName and non-executable.
- Executable ASCII and BOS names remain Name and executable.
- The normalized semantic ASTs are deeply equal.
