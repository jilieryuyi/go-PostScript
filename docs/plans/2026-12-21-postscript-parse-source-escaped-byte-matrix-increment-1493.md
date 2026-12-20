# Increment 1493 — ParseSource escaped-byte integration matrix

## Goal
Carry the existing exhaustive Lexer coverage for every byte following a backslash through the public ParseSource API, verifying that decoded literal-string bytes and raw source metadata survive AST construction in each composite context.

## Audit evidence
- Existing Lexer test `TestLexStringEscapesEveryFollowingByte` exercises all 256 possible bytes after a backslash and checks decoded bytes, raw token text, and source positions.
- Increment 1492 covers selected common escapes, escaped delimiters/backslash, octal lengths, and nested parentheses through ParseSource, but does not provide the exhaustive 256-byte parser integration matrix.
- Existing Parser tests are consolidated in `parser/parser_test.go`; no new test file is needed.
- The new matrix will extend integration coverage only; no production change is planned unless it exposes a reproducible Parser defect.

## Planned work
- [x] Archive this plan before implementation.
- [ ] Add a table-driven/exhaustive ParseSource regression for all 256 escaped-byte values.
- [ ] Exercise array, procedure, and dictionary value contexts without splitting tests into new files.
- [ ] Assert decoded byte values, String kind, non-executable attribute, raw Text/source slice, AST placement/order, and exact byte/line/column spans.
- [ ] Run full hosted CI on the final source SHA: gofmt, all tests, both 100% coverage gates, Race, all configured Fuzz targets, and Vet.
- [ ] Record the terminal CI result and update DEVELOPMENT_PLAN.md and DEVELOPMENT_STATUS.md before marking complete.

## Acceptance criteria
All 256 byte values following a backslash preserve the established Lexer semantics through ParseSource in all three composite contexts. Every AST node must retain the exact source spelling and byte-oriented span; all CI workflow steps must pass.

## Constraints
- Branch: `main` only.
- Keep Parser tests in `parser/parser_test.go`; do not add a new test file.
- Do not change production behavior without a demonstrated defect.
- Keep the distinction between 100% Go statement coverage and full PostScript language conformance explicit.

## CI correction checkpoint
- CI #3744 (run `50663289368`) on source SHA `93918e27d182e04ff69df6ccbcdb5504c66aab8e` failed at the gofmt check; the test step was skipped and dependent coverage/race checks therefore do not validate the new test.
- Diff review found one extra blank line before the newly appended test function in `parser/parser_test.go`.
- Removed the extra blank line in formatting-only commit `3f286522614a82c21800a816eb1ed9fa25e5c60d`.
- Replacement CI #3745 (run `50663403721`) is queued for the corrected source SHA; full validation remains pending.

## Test compile correction
- CI #3745 (run `50663403721`) confirmed gofmt passed, but `go test ./...` failed because a new diagnostic used `%s` with `NodeKind`; Go vet's printf analyzer reported the same type mismatch.
- Corrected the diagnostic verb to `%v` in commit `8aa1982d508ec30a7bf244f4372609ddf29540a8`.
- The Parser coverage, Race, Parser Fuzz, and Vet failures in #3745 are downstream compile failures from this same issue; Lexer grammar Fuzz itself passed.
- Replacement CI #3746 (run `50663632719`) is queued on the corrected source SHA; no completion claim until all workflow steps pass.

## Final validation — COMPLETED
- Corrected source SHA: `8aa1982d508ec30a7bf244f4372609ddf29540a8`.
- CI #3746 (run `50663632719`) completed with conclusion `success`.
- All 20 workflow steps passed: gofmt, full tests, Lexer/Parser 100% statement coverage gates, Race, all three Fuzz targets, Vet, diagnostic artifact upload, and cleanup.
- The exhaustive 256-byte × 3-context ParseSource matrix passed as part of the full Parser test suite.
