# Increment 1458 — Literal-string escapes through public ParseSource

Date: 2026-12-20
Branch: main
Status: COMPLETE

## Goal
Connect existing Lexer coverage for octal escapes, escaped delimiters, and escaped line continuations to the public Parser source API. Verify decoded string values and source positions survive parsing inside a composite object.

## Scope and result
- Added one focused integration test to the existing `parser/parser_test.go`.
- Parsed a top-level array containing literal strings with three-digit and one-digit octal escapes, escaped CRLF continuation, and raw CRLF normalization.
- Asserted decoded byte-exact values, exact raw token source text, AST shape, and source byte/line/column positions; also asserted following top-level operands remain correctly positioned.
- Added representative valid source to the existing Parser source Fuzz corpus.
- Kept Parser tests in the existing module test file; no new test file.
- No production change was required; this increment adds integration evidence for existing lexical behavior.

## CI corrections
- CI #3663 (`50642615195`) exposed incorrect source-position expectations; corrected across source commits `606c0fc1b758c82b858c3fcac7707cfb13450bdb` and `0cea002daf39e8f4f36fcf976b52a9b3df5805c3`.
- A separate stale expected start offset in `TestParsePreservesFormFeedCommentInsideComposite` was corrected in source commit `00c62278fd4096054a79b6933201ef647e73f07c`: the trailing integer begins at byte offset 15 / column 16.
- No production-code defect was found in these corrections.

## Final validation
- [x] CI #3666 (run `50642996625`) completed with conclusion `success` on source SHA `00c62278fd4096054a79b6933201ef647e73f07c`.
- [x] Go formatting passed.
- [x] `go test ./...` passed.
- [x] Lexer and Parser statement coverage reports and both 100.0% enforcement gates passed.
- [x] Race detector passed.
- [x] Lexer grammar Fuzz passed.
- [x] Parser source grammar Fuzz passed.
- [x] Parser arbitrary token-stream Fuzz passed.
- [x] `go vet ./...` passed.
- [x] Coverage and test/race diagnostics artifacts uploaded; all workflow steps and job cleanup completed successfully.
- [x] Root development plan, status, and log updated.

## Test organization
All Parser regression coverage remains in `parser/parser_test.go`; existing Lexer escape tests remain in `lexer/lexer_test.go`. No additional test file was created.

## Notes
Raw CRLF inside a literal string normalizes to a single LF in the decoded value; escaped CRLF is removed as a line continuation. This increment is focused public-API integration evidence, not a claim of complete PLRM conformance.
