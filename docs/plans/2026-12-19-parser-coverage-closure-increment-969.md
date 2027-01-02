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
- [x] Simplified Parser.parse to rely on the full token-stream preflight for missing/malformed/trailing EOF validation; preserved cursor positioning on EOF preflight errors.
- [ ] Cover structural payload validation in arrays, procedures, and dictionaries.
- [ ] Cover unterminated composite/dictionary and malformed child spans.
- [ ] Cover binary metadata and materialization budget validation.
- [ ] Cover adjacent source-coordinate delta rejection.
- [x] CI coverage artifact from run 2946 confirms 100% Parser statement coverage; Lexer coverage is also 100%. The package-specific coverage test steps succeeded.
- [x] Updated plan/status/log incrementally, including the EOF cursor contract and gofmt corrections.

## Validation evidence

- Run 2946 coverage artifact `parser-coverage-reports` contains no uncovered blocks in either `lexer.cover` or `parser.cover`.
- `go test -coverprofile=lexer.cover ./lexer` and `go test -coverprofile=parser.cover ./parser` completed successfully in that run.
- The full-suite step was skipped because the Go formatting gate failed on `parser/parser_test.go`; the formatting issue is being corrected separately. No full-repository test-pass claim is made.

## Acceptance

- New tests assert the expected SyntaxError conditions and parser state behavior.
- Tests remain in `parser/parser_test.go`; no new test file.
- Parser statement coverage reaches 100% as confirmed by CI.
- All tests are still required to pass; coverage alone is not a success signal.
