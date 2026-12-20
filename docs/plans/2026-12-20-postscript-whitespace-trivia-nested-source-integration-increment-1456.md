# Increment 1456 — PostScript whitespace and comment trivia in nested source integration

Date: 2026-12-20
Branch: `main`
Prerequisite: Increment 1455 passed hosted CI #3657.

## Goal
Validate the Lexer → Parser public-source integration across the complete PostScript whitespace byte set and the three conventional line-ending forms. The test should demonstrate that trivia bytes/comments separate adjacent encoded operands without becoming AST nodes or corrupting exact source spans.

## Audit
- [x] Lexer unit tests already enumerate legal PostScript whitespace bytes and reject vertical tab as whitespace.
- [x] Lexer tests cover comments, CR/LF/CRLF, mixed line endings, and deterministic positions.
- [x] Parser tests cover CRLF/comment trivia and encoded strings, but no single public ParseSource case combines the full legal whitespace byte set with mixed line endings and nested encoded strings.
- [x] Archived this incremental plan before source changes.

## Planned work
- [ ] Add one focused public `ParseSource` test built from bytes, using NUL, HT, LF, FF, CR, and SPACE as separators, plus CR/LF/CRLF comments.
- [ ] Place hex and ASCII85 strings in nested array/procedure/dictionary composites; assert trivia is not represented as AST nodes.
- [ ] Assert decoded values and exact token source slices/byte offsets for the encoded operands after mixed whitespace and line endings.
- [ ] Add the byte-oriented sample to the existing `FuzzParseSourcePublicAPIParity` corpus.
- [ ] Keep tests in `parser/parser_test.go`; do not create another test file.
- [ ] Run hosted CI; repair formatting, test, coverage, Race, Fuzz, and Vet failures.
- [ ] Update syntax support and cumulative plan/status/log; close only after every hosted gate passes.

## Constraints
- Work directly on `main`.
- No production changes unless a reproducible defect is found.
- Preserve Lexer and Parser 100% Go statement coverage.
- Keep related tests grouped together.
- This integration milestone is not a claim of complete PLRM conformance.

## Acceptance
- All legal PostScript whitespace bytes act as separators in public-source parsing.
- CR, LF, and CRLF comments do not alter AST structure or encoded-string payloads.
- Encoded token text and source offsets remain exact after mixed trivia.
- Hosted CI passes every configured gate.

## Implementation progress
- [x] Added `TestParseSourcePostScriptWhitespaceAndCommentsPreserveNestedEncodedStrings` to existing `parser/parser_test.go`.
- [x] The byte-built source includes NUL, HT, LF, FF, CR, CRLF and SPACE trivia, plus comments, across array/procedure/dictionary contexts.
- [x] Mixed hexadecimal and ASCII85 operands are checked for AST structure, decoded bytes, exact source slices, byte offsets, and CR/LF/CRLF-aware line/column positions.
- [x] Added the control-byte source sample to existing `FuzzParseSourcePublicAPIParity`; no new test file or production changes.
- Source commits: `5f3ca276b1eac8b006816f69c177192f11283a13`, corrected Fuzz seed escaping `79ac6d976d5e5f2f2deb8d6a904b62bd4ecb4aaf`.
- [ ] Hosted CI validation pending.

## CI correction
- [x] CI #3659 reported a compile-time type mismatch in the source-slice assertion (`[]byte` compared directly with `string`); Parser tests could not build, so Parser coverage was reported as 0.0% and downstream Parser checks failed as a consequence.
- [x] Corrected the assertion by converting the selected source byte slice to string before comparison in source commit `eafe1b88334b72e774406fed2dcea97eaebef422`.
- [ ] Re-run hosted CI and verify all checks independently pass.

- [x] Follow-up log inspection found the same byte-slice/string comparison pattern remained in the newly added whitespace integration helper at line 44883; the earlier fix addressed the mixed-encoding test but not this second helper.
- [x] Corrected the whitespace helper's source-slice assertion with an explicit string conversion in source commit `07e76682081c4b3794471901f83127574de42adb`.
- [ ] Validate the corrected source through all CI gates.

## Corrected CI progress
- [x] CI #3661 (`50641619893`) gofmt passed on source SHA `07e76682081c4b3794471901f83127574de42adb`.
- [x] CI #3661 full `go test ./...` passed.
- [ ] Lexer/Parser coverage reports and gates, Race, all Fuzz targets, Vet, diagnostics upload and job completion remain in progress/pending.

- [x] CI #3661 Lexer and Parser statement coverage reports completed; both 100.0% coverage gates passed.
- [x] CI #3661 Race detector passed.
- [ ] Lexer Fuzz, both Parser Fuzz targets, Vet and final cleanup remain in progress/pending.

- [x] CI #3661 Lexer grammar Fuzz passed.
- [x] CI #3661 Parser source grammar Fuzz passed.
- [ ] Parser arbitrary-token-stream Fuzz, Vet, diagnostics upload and job completion remain in progress/pending.

## Final validation closure
- [x] CI #3661 (run `50641619893`) passed on final source SHA `07e76682081c4b3794471901f83127574de42adb`.
- [x] gofmt and full `go test ./...` passed.
- [x] Lexer and Parser statement coverage reports completed and both 100.0% gates passed.
- [x] Race detector passed.
- [x] Lexer grammar Fuzz, Parser source grammar Fuzz, and Parser arbitrary-token-stream Fuzz passed.
- [x] Vet passed; diagnostics uploaded and job completed.
- [x] Increment 1456 is closed.
- CI run: https://github.com/jilieryuyi/go-PostScript/actions/runs/50641619893
