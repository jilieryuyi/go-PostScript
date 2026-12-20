# Increment 1438 — Public-source IEEE-754 BOS real integration

Date: 2026-12-20
Branch: `main`

## Goal
Exercise finite and non-finite scale-zero BOS Type 2 IEEE-754 real records through the public `ParseSource(source)` entry point, not only the lower-level `New(tokens).Parse()` path.

## Planned work
- [x] Verify Increment 1437 final CI #3626 passed all required validation gates.
- [x] Inspect the existing finite and non-finite IEEE-754 BOS parser tests; confirm they already cover token types 128–131 and the relevant bit-pattern matrix but call the lower-level token parser.
- [x] Archive this incremental plan before changing tests.
- [ ] Update the existing grouped non-finite IEEE-754 BOS test to assert rejection through `ParseSource(source)`, retaining lexer payload and diagnostic assertions.
- [ ] Update the existing finite IEEE-754 BOS test to assert AST values through `ParseSource(source)`, retaining bit-exact value and signed-zero assertions.
- [ ] Keep the cases in `parser/parser_test.go`; do not add test files or change production code unless a reproducible API defect is exposed.
- [ ] Validate gofmt, `go test ./...`, Lexer/Parser 100% statement coverage and gate, Race, all configured Fuzz targets, and Vet in hosted CI.
- [ ] Record any CI failures and corrections; close the increment only after a green run for the final source revision.

## Constraints
- Work directly on `main`; do not create a branch.
- Keep parser-module tests grouped in the existing `parser/parser_test.go`.
- Do not claim local test execution; hosted CI is the validation source.
- CI failures do not block continuing, but must be diagnosed and corrected before closure.

## Acceptance
- Finite binary32 patterns (including positive/negative zero, subnormal, normal, and extrema) survive public `ParseSource` as bit-exact float64 representations.
- Positive infinity, negative infinity, and NaN remain rejected through public `ParseSource` with the existing `SyntaxError` message and BOS source position.
- All required CI gates pass on the final source commit.

- [x] Updated the non-finite IEEE-754 BOS test to exercise rejection through `ParseSource(source)`, retaining the three exceptional bit patterns and exact syntax-error message/position assertions.
- [x] Updated the finite IEEE-754 BOS test to exercise AST construction through `ParseSource(source)`, retaining all eight bit patterns and bit-exact/signed-zero assertions.
- Source test commit: `645b20fe556edf6d8a103da875d7c75df7af89c7`; hosted CI validation pending.
