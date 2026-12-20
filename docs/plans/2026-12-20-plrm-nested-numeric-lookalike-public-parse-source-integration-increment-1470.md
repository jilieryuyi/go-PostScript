# Increment 1470 — Nested numeric-lookalike names through public ParseSource

Status: IN PROGRESS

## Goal
Verify that malformed numeric-looking spellings remain executable PostScript names when nested in arrays, procedures, and dictionary values, while valid numbers and literal names retain their distinct AST classifications.

## Audit
- Increment 1466 covers numeric-lookalike spellings at the top level through ParseSource.
- Existing nested numeric integration covers valid numbers in arrays/procedures/dictionaries, but not malformed numeric-lookalike names in those contexts.
- Keep the test suite consolidated in parser/parser_test.go; do not add a test file.

## Implementation
- [ ] Add a focused table-driven public ParseSource integration test with array, procedure, and dictionary contexts.
- [ ] Include malformed lookalikes `23A`, `1e+`, `1.2.3`, and `16#gg`, distributed across the three composite forms.
- [ ] Assert each lookalike is an executable `lexer.Name` AtomNode with its exact string value and original spelling.
- [ ] Assert neighboring valid numeric atoms and literal-name dictionary keys retain their existing token kinds, values, and non-executable semantics.
- [ ] Assert exact source byte/line/column spans and source slices, including a CRLF comment prefix.
- [ ] Extend an existing parser fuzz seed only if it adds distinct value without duplicating the deterministic matrix.
- [ ] Keep all tests in parser/parser_test.go; no new test files.

## Validation
- [ ] gofmt check.
- [ ] go test ./...
- [ ] Lexer and Parser statement coverage gates remain at 100%.
- [ ] Race Detector.
- [ ] All configured Fuzz targets.
- [ ] go vet ./....
- [ ] Diagnostics upload and runner cleanup complete.
- [ ] Record final tested source SHA and CI run; mark this increment complete only after the full workflow succeeds.

## Notes
- Development branch: main.
- CI failures must be investigated and corrected; canceled runs are not treated as source failures.
- CI 100% statement coverage is not a claim of complete PLRM grammar conformance.
