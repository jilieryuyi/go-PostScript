# Parser statement-coverage closure — Increment 969

## Evidence

CI coverage artifact from run 2926 (source commit `d3085a0`) reports 16 uncovered Parser blocks:
- `parser.go:498-503`: missing EOF after parsing a token stream.
- `parser.go:506-515`: malformed EOF span/payload and trailing tokens after EOF.
- `parser.go:598-600`: binary object materialization error propagation.
- `parser.go:679-681`, `714-718`, `749-751`: structural token payload validation at array/procedure/dictionary boundaries.
- `parser.go:711-716`, `770-775`: missing composite/dictionary terminators and malformed child spans.
- `parser.go:810-820`: binary sequence metadata validation for nil/invalid token type and extended header size.
- `parser.go:863-865`: nil materialization counter.
- `parser.go:1111-1113`: source coordinate delta validation between adjacent tokens.

## Scope

- Continue directly on `main`.
- Keep all Parser tests in the existing `parser/parser_test.go`.
- Add focused malformed-token and binary-graph fixtures using the package's existing test helpers and public token structures.
- Do not weaken parser validation or modify assertions merely to satisfy coverage.
- Keep full-suite failures separate from coverage progress.

## Checklist

- [x] Archive plan before implementation.
- [ ] Cover missing EOF, malformed EOF, and tokens after EOF.
- [ ] Cover structural payload validation in arrays, procedures, and dictionaries.
- [ ] Cover unterminated composite/dictionary and malformed child spans.
- [ ] Cover binary metadata and materialization budget validation.
- [ ] Cover adjacent source-coordinate delta rejection.
- [ ] Run/inspect fresh Parser coverage artifact and reach 100%.
- [ ] Update plan/status/log incrementally.

## Acceptance

- New tests assert the expected SyntaxError conditions and parser state behavior.
- Tests remain in `parser/parser_test.go`; no new test file.
- Parser statement coverage reaches 100% as confirmed by CI.
- All tests are still required to pass; coverage alone is not a success signal.
