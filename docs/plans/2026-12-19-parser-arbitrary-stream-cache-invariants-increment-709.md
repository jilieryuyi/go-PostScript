# Increment 709 — arbitrary token stream Parse cache invariants

Date: 2026-12-19
Branch: main
Status: In progress

## Objective
Strengthen the existing arbitrary-token-stream fuzz target with public Parse() cache invariants. Existing fuzzing validates no panic and AST shape for successful parses, while specialized fuzzers cover selected malformed payloads. This increment checks repeated calls for every generated stream without adding another fuzz target or test file.

## Work
- [x] Archive this incremental plan before implementation.
- [ ] Extend existing FuzzParserArbitraryTokenStreams in parser/parser_test.go.
- [ ] For successful input, require repeated Parse() to return the same Program pointer and same nil error.
- [ ] For failed input, require repeated Parse() to return nil Program and the identical cached error object.
- [ ] Snapshot parser cursor/depth after first call and require repeated call not to mutate them.
- [ ] Update plan, DEVELOPMENT_PLAN.md, DEVELOPMENT_STATUS.md, and DEVELOPMENT_LOG.md.
- [ ] Execute gofmt and focused fuzz seed tests / go test ./parser / go test ./... / race / vet if an execution environment is available; report only observed results.

## Constraints
- Reuse the existing fuzz target and existing parser/parser_test.go.
- No production changes and no new test file.
- Preserve existing arbitrary token generation and AST validation.
- CI failures do not block further increments; do not claim unexecuted tests passed.
