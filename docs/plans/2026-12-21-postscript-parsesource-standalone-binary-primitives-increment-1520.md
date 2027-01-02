# Increment 1520 — ParseSource standalone binary primitive integration matrix

## Goal
Close the end-to-end parser integration gap for standalone PostScript binary primitive token types 132–146. Verify that decoded primitive tokens become the correct AST atoms in top-level and nested source contexts without losing raw token bytes or source spans.

## Plan
- [ ] Archive this plan before implementation.
- [ ] Audit existing tests and confirm standalone binary primitive ParseSource coverage beyond int32 is not represented as a complete matrix.
- [ ] Add one table-driven integration test to the existing parser/parser_test.go for token types 132–146: signed integers, fixed-point, big/little/native float32, boolean, short/long strings, and encoded literal/executable system names.
- [ ] Exercise every case at top-level, array, procedure, and dictionary-value contexts.
- [ ] Assert AST node kind, lexer token kind, exact decoded value, executable attribute, raw Token.Text bytes, exact source slice, and token byte offsets; append a following ASCII integer to verify parser continuation and root ordering.
- [ ] Run gofmt, focused Parser tests, full tests, and hosted CI on the exact final source SHA.
- [ ] Require 100% Lexer/Parser statement coverage, Race, all three Fuzz targets, Vet, and diagnostics upload before completion.

## Constraints
- Work only on main.
- Test-only unless a reproducible production defect is found.
- Keep Parser tests consolidated in parser/parser_test.go; do not add a new test file.
- Do not weaken existing assertions or coverage gates.

## Baseline
- Increment 1519 completed with CI #3811 / run 50678259447 successful on source SHA 3d572e009aade33716bee9ec87ab0cf061a810ed.
- Current main HEAD at planning: cf5d5be46acd6469e8c0a7c626a12b384d066d99.
- CI baseline: gofmt, full tests, Lexer/Parser 100% statement coverage, Race, three Fuzz targets, Vet, and diagnostics all passed.

## Status
PLANNED — archived before implementation.


## Implementation update
- [x] Confirmed existing ParseSource integration had standalone binary int32 coverage but lacked a single matrix spanning primitive types 132–146.
- [x] Added 16 standalone primitive cases (132–146, including both boolean values) across top-level, array, procedure, and dictionary-value contexts: 64 integration combinations.
- [x] Asserted AST node kind, lexer token kind, decoded value, executable/literal attribute, exact raw Token.Text bytes, source slice, token start/end byte-line-column positions, and following ASCII integer continuity.
- [x] Kept the test in existing parser/parser_test.go; no new test file and no production code changes.
- Source commit: 6173bc3518617473296e20aaf4e6b84e69ac87e3.
- [ ] Focused Parser test and full hosted CI on exact source SHA must pass.
- Status: IMPLEMENTED — ACCEPTANCE PENDING CI.


### CI #3812 initial results
- [ ] gofmt failed: the newly added inline native-endian float32 byte builder is not formatted by gofmt; fix after this run reaches terminal state to avoid cancelling its remaining checks.
- [x] Lexer and Parser coverage collection and 100.0% enforcement passed.
- [x] Race detector passed.
- [x] Lexer grammar Fuzz passed.
- [ ] Full tests were skipped because gofmt failed; Parser source Fuzz is running, remaining Fuzz/Vet/diagnostics pending.
- Status remains IMPLEMENTED — ACCEPTANCE PENDING.


### CI #3812 remediation
- [x] CI #3812 reached terminal FAILURE; gofmt was the only failing gate and the test step was skipped.
- [x] All remaining executed gates passed: Lexer/Parser 100.0% coverage, Race, all three Fuzz targets, Vet, and diagnostics upload.
- [x] Replaced the inline native-endian float32 fixture closure with a prebuilt byte slice in source commit 9265e9e81aa5cf99cc59f324920f5c8488375a87.
- [ ] Replacement full CI must pass on the corrected source SHA before acceptance.
- Status: FIX APPLIED — REPLACEMENT CI PENDING.


### CI #3813 remediation
- [x] CI #3813 confirmed gofmt remained the only failing gate; all other executed gates passed (coverage, Race, three Fuzz targets, Vet, diagnostics).
- [x] Inspected the exact file tail and reproduced gofmt locally: the appended top-level test had two redundant blank lines before its declaration.
- [x] Removed the redundant blank lines in source commit ed768b0e9b9de03a006d49dfc751d4c0a35a5a72. The native-endian fixture is also now a simple prebuilt byte slice.
- [ ] Replacement CI must pass gofmt and the full test suite plus all other gates.


### CI #3814 progress
- [x] CI #3814 checks out corrected source SHA ed768b0e9b9de03a006d49dfc751d4c0a35a5a72.
- [x] gofmt passed.
- [x] Full `go test ./...` passed.
- [ ] Lexer/Parser coverage enforcement, Race, three Fuzz targets, Vet, and diagnostics are running/pending.
- Status remains IMPLEMENTED — ACCEPTANCE PENDING.


### CI #3814 additional gates
- [x] Lexer and Parser coverage collection completed.
- [x] Both 100.0% statement coverage enforcement gates passed.
- [x] Coverage reports uploaded.
- [ ] Race, three Fuzz targets, Vet, and diagnostics remain pending.


### CI #3814 additional gates
- [x] Race detector passed.
- [ ] Lexer grammar Fuzz, Parser source Fuzz, Parser arbitrary-token-stream Fuzz, Vet, and diagnostics remain pending.


### Final acceptance — CI #3814
- [x] CI #3814 / run 50679058856 completed SUCCESS on exact source SHA ed768b0e9b9de03a006d49dfc751d4c0a35a5a72.
- [x] gofmt passed.
- [x] Full `go test ./...` passed, including all 64 ParseSource primitive/context combinations.
- [x] Lexer and Parser statement coverage enforcement passed at 100.0% each.
- [x] Race detector passed.
- [x] Lexer grammar Fuzz passed.
- [x] Parser source grammar Fuzz passed.
- [x] Parser arbitrary-token-stream Fuzz passed.
- [x] `go vet ./...` passed.
- [x] Coverage and test/race diagnostic artifacts uploaded successfully.
- Status: COMPLETED.
