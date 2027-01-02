# Increment 1492 — Literal-string escape ParseSource integration matrix

## Goal
Extend public ParseSource integration coverage from line-ending continuation behavior to the remaining literal-string escape forms, proving that Lexer-decoded bytes and original source spelling survive AST construction in composite objects.

## Normative basis
Adobe, *PostScript Language Reference*, Third Edition, §3.2.3 (文字串). The test scope is limited to documented backslash escapes, octal escapes, escaped delimiters/backslash, and nested parentheses; it does not claim complete language conformance.

## Planned work
- [x] Archive this plan before implementation.
- [x] Inspected the existing ParseSource string integration coverage and kept the new cases focused on escape forms not asserted by Increment 1491.
- [x] Added a compact table-driven ParseSource integration matrix to existing `parser/parser_test.go`.
- [x] Covered common one-character escapes, escaped parentheses/backslash, one/two/three-digit octal escapes, and nested literal parentheses.
- [x] Included array, procedure, and dictionary contexts and verified the composite AST ordering.
- [x] Asserted decoded Value, exact raw Text/source slice, String token kind, non-executable attribute, and byte/line/column spans.
- [x] Kept Parser tests consolidated in `parser/parser_test.go`; no new test file.
- [x] Full hosted CI completed successfully on final source SHA `8fdeafc78eb39f58924d8d820084029f2fd26cff`: gofmt, all tests, Lexer/Parser 100% statement-coverage gates, Race, all three configured Fuzz targets, Vet, diagnostics upload, and cleanup.
- [x] Recorded terminal CI run #3743 (`50662811158`) with conclusion `success`; the only test job and all 20 workflow steps completed successfully.

## Implementation checkpoint — COMPLETED
- Added `TestParseSourceLiteralStringEscapeMatrixPreservesValuesAndSpans` to the existing parser test file.
- The matrix checks common escapes, escaped delimiters/backslash, octal escapes of varying lengths, nested parentheses, and array/procedure/dictionary AST placement.
- Tests assert decoded values, exact source spelling, token metadata, and source positions.
- No production code changes; no new test file.
- Source commits: `2906843f605811e6b9dd8d77ac2ba0eab1c3f97a` (test addition), `8fdeafc78eb39f58924d8d820084029f2fd26cff` (formatting cleanup).
- [x] CI #3743 (`50662811158`) passed every workflow step on final source SHA `8fdeafc78eb39f58924d8d820084029f2fd26cff`.

## Final validation
- Workflow run: [CI #3743](https://github.com/jilieryuyi/go-PostScript/actions/runs/50662811158).
- Final source SHA: `8fdeafc78eb39f58924d8d820084029f2fd26cff`.
- Job `test`: completed, conclusion `success`.
- Steps passed: gofmt, full tests, Lexer and Parser 100% coverage gates, Race, Lexer grammar Fuzz, Parser source grammar Fuzz, arbitrary token-stream Fuzz, Vet, diagnostics upload, and cleanup.

## Acceptance criteria
The public ParseSource API retains literal-string decoding and source metadata for the selected escape forms; composite children remain correctly ordered; focused tests and every hosted CI step pass on the final source SHA.

## Dependencies and constraints
- Increment 1491 is validated on source SHA `3058848f70efb0956174c170c0dea017f0c8fed3`; Go CI run #3741 (`50662441218`) completed successfully with all 20 workflow steps passing, including both 100% coverage gates, Race, three Fuzz targets, and Vet.
- No production change unless the new integration matrix demonstrates a real Parser defect.
- No new test file; tests for the same module stay grouped.
