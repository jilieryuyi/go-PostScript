# Increment 1458 — Literal-string escapes through public ParseSource

Date: 2026-12-20
Branch: main
Status: IN PROGRESS

## Goal
Connect existing Lexer coverage for octal escapes, escaped delimiters, and escaped line continuations to the public Parser source API. Verify decoded string values and source positions survive parsing inside a composite object.

## Scope
- Add one focused integration test to the existing `parser/parser_test.go`.
- Parse a top-level array containing literal strings with three-digit and one-digit octal escapes, escaped CRLF continuation, and raw CRLF normalization.
- Assert decoded byte-exact values, exact raw token source text, AST shape, and source byte/line/column positions; also assert following top-level operands remain correctly positioned.
- Add representative valid source to the existing Parser source Fuzz corpus.
- Keep Parser tests in the existing module test file; do not create another test file.
- No production change unless the public integration test exposes a real defect.

## Acceptance
- [ ] Public `ParseSource` regression exercises octal decoding, escaped CRLF continuation, and raw CRLF normalization in one nested source.
- [ ] AST values and exact raw source spans are verified, including following operands.
- [ ] `gofmt` and `go test ./...` pass.
- [ ] Hosted CI passes Lexer/Parser 100% statement coverage gates, Race, all configured Fuzz targets, Vet, and job completion.
- [ ] Any CI failure is diagnosed, corrected on `main`, and revalidated before closure.
- [ ] Root development plan, status, and log are updated; mark COMPLETE only after green CI.

## Test organization
Reuse `parser/parser_test.go`; existing Lexer escape tests remain in `lexer/lexer_test.go`. No new test files.

## Risks / notes
- This is integration coverage for already-supported lexical semantics, not a new escape-language feature.
- Raw CRLF inside a literal string normalizes to a single LF in the decoded value; escaped CRLF is removed as a line continuation.

## CI correction
- CI #3663 (`50642615195`) rejected incorrect expected byte offsets and line/column positions in the new regression; formatting and coverage collection/gates passed, but the test failure prevents treating the run as valid.
- Corrected the expected spans in source commit `606c0fc1b758c82b858c3fcac7707cfb13450bdb`. Replacement hosted CI must pass all gates before closure.

- CI diagnostics refined the correction: the decoded octal byte expectation must be the BEL character (`\a` in the Go literal), the escaped-CRLF string ends at line 2 column 7, and the raw-CRLF string ends at line 3 column 3. Corrected in source commit `0cea002daf39e8f4f36fcf976b52a9b3df5805c3`.
- CI #3663 was superseded; CI #3665 validates the corrected source.

- CI #3664 revealed an additional pre-existing test expectation mismatch in `TestParsePreservesFormFeedCommentInsideComposite`: the trailing `3` begins at offset 15/column 16 after the closing bracket and space. Updated the expected start position in commit `00c62278fd4096054a79b6933201ef647e73f07c`.
