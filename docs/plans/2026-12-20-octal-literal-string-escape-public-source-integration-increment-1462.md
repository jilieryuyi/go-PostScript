# Increment 1462 — Octal literal-string escape integration through public ParseSource

Date: 2026-12-20
Branch: main
Status: PLANNED

## Goal
Extend public Parser integration for PostScript literal-string octal escapes, whose lexical edge cases are already covered by Lexer tests but are not yet explicitly asserted through ParseSource.

## Evidence and rationale
- `lexer/lexer_test.go` contains `TestLexStringOctalEscapeConsumesAtMostThreeDigits`, covering one-, two-, and three-digit octal escapes, the fourth-digit boundary, and octal values above 255.
- Lexer also tests every escaped byte and truncated octal sequences.
- `parser/parser_test.go` currently exercises mixed encoded strings and common literal escapes, but the public ParseSource integration does not explicitly cover the octal digit-count / overflow boundary matrix.

## Scope
- Add one table-driven public ParseSource integration test to existing `parser/parser_test.go`.
- Cover one-, two-, and three-digit octal escapes; three-digit values above 255 (PostScript byte truncation); and a fourth octal digit that must remain an ordinary following character.
- Assert decoded byte values, non-executable AST literal classification, exact raw token spelling and source slice, exact token byte/line/column spans, and the following `/after 9` operands and spans.
- Add representative octal-boundary seeds to existing `FuzzParserNeverPanics` corpus.
- No production changes unless a reproducible defect is found.

## Acceptance
- [ ] Existing Lexer and Parser tests reviewed; no duplicate coverage or new test files.
- [ ] Public ParseSource integration covers octal lengths 1/2/3, >255 truncation, and fourth-digit boundary.
- [ ] Decoded bytes, raw spelling/source slices, AST literal state, token spans, and following operands asserted.
- [ ] Fuzz corpus contains representative octal boundary inputs.
- [ ] gofmt and `go test ./...` pass.
- [x] Hosted CI #3673 (`50645356296`) passed formatting, full tests, 100.0% Lexer/Parser coverage, Race, all three Fuzz targets, Vet, diagnostics upload, and cleanup.
- [x] No failures remained; the complete CI workflow succeeded.
- [x] Updated detailed plan, root plan, status, and log; increment closed after CI success.

## Test organization
Use existing `parser/parser_test.go` and its existing Fuzz target. Do not create another test file.

## Risks / constraints
- Octal escapes consume at most three digits.
- The decoded value is a single byte; values above 255 are reduced to the low eight bits.
- A fourth octal digit is not consumed by the escape and remains part of the string.
- Source spans are byte-based and must preserve the original escape spelling.

 
## Implementation update
- Added table-driven public ParseSource coverage for one-, two-, and three-digit octal escapes, byte truncation for `\777`, and preservation of the fourth octal digit after `\123`.
- Assertions cover decoded bytes, AST literal classification, exact raw spelling/source slice, token byte/line/column spans, and following `/after 9` operand spans.
- Added representative one-digit and fourth-digit boundary seeds to `FuzzParserNeverPanics`.
- Tests remain in `parser/parser_test.go`; no production changes and no new test files.
- Source commit: `9b2d47be70aa769abe858eab0709f6b0ebffd245`.
- Hosted CI validation pending.


## Validation closure
- Final tested source SHA: `9b2d47be70aa769abe858eab0709f6b0ebffd245`.
- CI #3673 (`50645356296`) completed with conclusion `success`; formatting, full tests, Lexer/Parser 100.0% statement coverage, Race, all three Fuzz targets, Vet, diagnostics upload, and cleanup passed.
- Increment 1462 is COMPLETE.
