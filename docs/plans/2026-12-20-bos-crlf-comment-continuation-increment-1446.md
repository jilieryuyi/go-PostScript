# Increment 1446 — BOS continuation across CRLF comments

Date: 2026-12-20
Branch: `main`

## Goal
Verify that a CRLF-terminated ASCII comment immediately following a BOS operand inside nested composites does not disrupt subsequent dictionary operands or their source positions.

## Planned work
- [x] Confirm Increment 1445 CI #3637 (run `50618307992`) passed all gates on source SHA `ae7a28caa32c35a19e7895274613352b0da7a382`.
- [x] Inspect existing BOS/CRLF token-boundary and nested dictionary tests; keep the new case in `parser/parser_test.go`.
- [x] Archive this plan before source changes.
- [ ] Add a public `ParseSource` case with a BOS value inside nested ASCII composites, followed immediately by a CRLF-terminated comment and another dictionary key/value pair.
- [ ] Assert BOS wrapper byte span, AST sibling/key-value order, and exact line/column/byte spans of the post-comment operands.
- [ ] Validate gofmt, `go test ./...`, Lexer/Parser 100% statement coverage and gate, Race, all configured Fuzz targets, and Vet in hosted CI.
- [ ] Record/correct any CI failures and close only after all gates pass on the final source revision.

## Constraints
- Direct development on `main`; no feature branches.
- Keep related tests in `parser/parser_test.go`; do not add test files.
- Incrementally update this plan, `DEVELOPMENT_PLAN.md`, `DEVELOPMENT_STATUS.md`, and `DEVELOPMENT_LOG.md`.
- Hosted CI is the validation source; do not claim local test execution.
- CI failures do not block continuing development but must be diagnosed and fixed.

## Acceptance
- Public-source parsing resumes after a BOS payload and CRLF-terminated comment.
- The following dictionary pair remains in source order.
- BOS and following operand byte/line/column spans match their exact source positions.
- All hosted CI gates pass on the final source commit.


- [x] Added `TestParseSourceBOSCRLFCommentPreservesFollowingDictionarySpans` to `parser/parser_test.go`.
- [x] Covered a BOS integer value in a nested ASCII dictionary, a CRLF-terminated comment, and the following `/after 11` pair.
- [x] Asserted BOS wrapper span, dictionary pair order, and exact byte/line/column spans for the post-comment key and value.
- Source test commit: `7762930b57b7d33933aba024a01bbfba7ee725b2`; hosted CI validation pending.


## CI failure and correction
- Initial CI #3638 (run `50618606952`) exposed an undeclared `bytes` package reference in the new test; parser tests, parser fuzz targets, Vet, and downstream race/coverage checks consequently failed to build.
- Corrected the test to use the already imported `strings` package; no production changes or new imports were needed.
- Fix commit: `12e56a50cac0fa03027a128d09218005446885fd`; rerun CI pending.
