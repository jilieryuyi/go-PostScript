# Increment 1494 — ParseSource exhaustive three-digit octal integration matrix

## Goal
Extend the existing exhaustive Lexer octal-string coverage through the public ParseSource API, validating all three-digit octal escape values and their byte truncation semantics inside composite AST nodes.

## Audit evidence
- Existing Lexer test `TestLexStringOctalEscapesExhaustive` iterates all 512 values from octal 000 through 777 and asserts the decoded byte is `byte(value)`.
- Increment 1492 covers selected one/two/three-digit octal examples through ParseSource; Increment 1493 covers all 256 possible single bytes following a backslash, including single-digit octal escapes.
- The remaining integration gap is exhaustive three-digit octal decoding (including values above 0377) through ParseSource.
- Parser tests remain consolidated in `parser/parser_test.go`; no new test file is needed.

## Planned work
- [x] Archive this plan before implementation.
- [ ] Add ParseSource coverage for all 512 three-digit octal escape values (000–777).
- [ ] Exercise array, procedure, and dictionary value contexts.
- [ ] Verify decoded byte truncation, trailing sentinel byte preservation, raw Text/source slices, String/non-executable metadata, AST placement, and exact byte/line/column spans.
- [ ] Run full hosted CI on the final source SHA: gofmt, all tests, both 100% coverage gates, Race, all three Fuzz targets, and Vet.
- [ ] Record the terminal CI result and update DEVELOPMENT_PLAN.md and DEVELOPMENT_STATUS.md before marking complete.

## Acceptance criteria
All 512 three-digit octal values produce the same decoded bytes through ParseSource as the existing Lexer contract, in each of the three composite contexts. All CI workflow steps pass.

## Constraints
- Branch: `main` only.
- Keep tests in `parser/parser_test.go`; do not create a new test file.
- No production change unless a reproducible Parser defect is found.
- 100% Go statement coverage is a separate metric from language conformance.

## Formatting checkpoint
- CI #3747 (run `50663896829`) identified an extra blank line before the new test function; gofmt failed and the test step was skipped.
- Removed the extra blank line in formatting-only commit `0b1d007f1a4870df8ece08d29c821fc588451200`.
- Replacement CI #3748 (run `50663919298`) is pending for the corrected source SHA; final validation remains open.
