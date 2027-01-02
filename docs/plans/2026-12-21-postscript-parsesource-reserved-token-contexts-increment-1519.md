# Increment 1519 — ParseSource reserved binary-token errors across parser contexts

## Goal
Extend the binary token 147/148 and 150–159 lexical-error contract from top-level input to nested arrays, procedures, and dictionary parsing, ensuring parser context does not wrap or shift the original lexical diagnostic.

## Plan
- [ ] Archive this plan before implementation.
- [ ] Audit existing ParseSource tests for nested-context coverage of Display PostScript-only tokens 147/148 and unassigned tokens 150–159.
- [ ] Extend the existing consolidated parser/parser_test.go reserved-token matrix to top-level, array, procedure, and dictionary-value contexts without creating another test file.
- [ ] For every token/context pair assert nil Program, *lexer.LexError, exact diagnostic, and exact token-start byte/line/column.
- [ ] Retain a valid root/key before the invalid token and trailing bytes after it to test failure atomicity.
- [ ] Run gofmt and focused Parser tests.
- [ ] Run full hosted CI on the exact final source SHA: full tests, 100% Lexer/Parser statement coverage, Race, all three Fuzz targets, Vet, and diagnostics upload.

## Constraints
- Work only on main.
- Test-only unless a reproducible parser defect is found.
- Keep tests for the Parser module together in parser/parser_test.go.
- Do not weaken existing assertions or create new test files.

## Baseline
- Increment 1518 accepted by CI #3810 / run 50677862710 on source SHA 4ab7a35cd6fa3a0c4851bf0a8d777ad33b1c9255.
- CI #3810 passed gofmt, full tests, 100% Lexer/Parser coverage, Race, three Fuzz targets, Vet, and diagnostics upload.

## Status
PLANNED — plan archived before implementation.


## Implementation update
- [x] Audited existing coverage: the prior 12-token matrix exercised top-level input only.
- [x] Expanded the same consolidated table-driven matrix to all 12 token types across top-level, array, procedure, and dictionary-value contexts (48 cases).
- [x] Each case includes valid preceding context content and trailing bytes; asserts nil Program, *lexer.LexError, exact message, and exact byte/line/column position.
- [x] Kept all tests in parser/parser_test.go; no new test file and no production code changes.
- Source commit: 3d572e009aade33716bee9ec87ab0cf061a810ed.
- [ ] Focused Parser tests and full hosted CI on exact final source SHA must pass.
- Status: IMPLEMENTED — ACCEPTANCE PENDING CI.


### CI #3811 progress
- [x] CI #3811 / run 50678259447 checks out exact source SHA 3d572e009aade33716bee9ec87ab0cf061a810ed.
- [x] gofmt passed.
- [x] Full `go test ./...` passed.
- [x] Lexer and Parser coverage gates passed at 100.0% each.
- [ ] Race, three Fuzz targets, Vet, and diagnostics are pending.
- Status remains IMPLEMENTED — ACCEPTANCE PENDING.


### CI #3811 additional gates
- [x] Race detector passed.
- [ ] Lexer Fuzz, Parser source Fuzz, Parser token-stream Fuzz, Vet, and diagnostics remain pending.


### Final acceptance — CI #3811
- [x] CI #3811 / run 50678259447 completed SUCCESS on exact source SHA 3d572e009aade33716bee9ec87ab0cf061a810ed.
- [x] gofmt and full `go test ./...` passed.
- [x] Lexer and Parser statement coverage enforcement passed at 100.0% each.
- [x] Race detector passed.
- [x] Lexer grammar Fuzz passed.
- [x] Parser source grammar Fuzz passed.
- [x] Parser arbitrary-token-stream Fuzz passed.
- [x] `go vet ./...` passed.
- [x] Coverage and test/race diagnostic artifacts uploaded successfully.
- Status: COMPLETED.
