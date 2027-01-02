# Increment 1308 — Type 6 Resolver outcome and token payload semantics

- Date: 2026-12-20
- Branch: main
- Workstream: PS-002 — Resolver and name semantics
- Status: implementation committed; validation pending

## Scope
Validate how BOS Type 6 records materialize when the system-name resolver succeeds with an empty string or declines a non-empty candidate. Check the complete token payload rather than only the AST kind.

## Tasks
- [x] Add Type 6 Resolver hit with empty name and found=true.
- [x] Add Type 6 Resolver miss with non-empty candidate and found=false.
- [x] Assert Token.Kind, Token.Value, Token.Text, and AST Executable for each case.
- [x] Confirm miss retains the original EncodedSystemName payload.
- [x] Keep tests in parser/parser_test.go.
- [ ] Run gofmt and focused Parser tests.
- [ ] Run full tests, race, vet, fuzz, and lexer/parser coverage.
- [ ] Confirm GitHub Actions execution and repair demonstrated failures.

## Validation honesty
No local Go execution is available through the repository connector. No tests or coverage are marked passed until an actual runner executes them.

## Acceptance criteria
- Empty string with found=true is retained as a successful resolution.
- found=false ignores the candidate and retains the encoded payload.
- Type 6 remains ImmediatelyEvaluatedName and non-executable in both cases.
- Token Text accurately reflects the resulting Value.
