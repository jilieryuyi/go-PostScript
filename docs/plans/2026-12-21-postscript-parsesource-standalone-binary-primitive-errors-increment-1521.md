# Increment 1521 — ParseSource standalone binary primitive failure matrix

## Goal
Verify that malformed standalone binary primitive tokens (types 132–146) fail atomically through the public ParseSource API in all major parser contexts, preserving the original lexical diagnostic and exact token-introducer position.

## Plan
- [ ] Archive this plan before implementation.
- [ ] Audit existing tests for ParseSource-level malformed standalone primitive coverage beyond lexer-only error tests.
- [ ] Add a table-driven matrix to the existing parser/parser_test.go covering truncated integer/real/fixed-point/string/system-name payloads and invalid fixed-point/boolean values.
- [ ] Exercise each malformed token after valid content in top-level, array, procedure, and dictionary-value contexts, with trailing valid source after the error.
- [ ] Assert nil Program, *lexer.LexError, exact diagnostic message, and exact byte/line/column position at the binary token introducer.
- [ ] Keep all tests in parser/parser_test.go; no new test file or production changes unless a defect is proven.
- [ ] Run gofmt, focused Parser tests, full tests, and hosted CI on the exact source SHA.
- [ ] Require 100% Lexer/Parser coverage, Race, all three Fuzz targets, Vet, and diagnostics upload.

## Constraints
- Work only on main.
- Do not weaken existing assertions or coverage requirements.
- Group Parser tests in parser/parser_test.go.

## Baseline
- Increment 1520 completed with CI #3814 / run 50679058856 successful on source SHA ed768b0e9b9de03a006d49dfc751d4c0a35a5a72.
- CI #3814 passed gofmt, full tests, 100% Lexer/Parser statement coverage, Race, all three Fuzz targets, Vet, and diagnostics upload.
- Current main HEAD at planning: 3939c8f63ad048b2e03a35e42368c3a9b459a451.

## Status
PLANNED — archived before implementation.


## Implementation update
- [x] Audited existing integration coverage; malformed standalone primitive cases were largely verified at Lexer level, with limited public ParseSource failure-atomicity coverage.
- [x] Added 21 malformed primitive cases spanning token types 132–146, including truncated headers/payloads and invalid fixed-point/boolean values.
- [x] Exercised each malformed token in top-level, array, procedure, and dictionary-value contexts (84 combinations), with valid preceding content, CRLF before the token, and trailing source after it.
- [x] Asserted nil Program, *lexer.LexError, exact diagnostic message, and exact byte offset/line/column at the binary token introducer.
- [x] Kept all tests in parser/parser_test.go; no production code changes and no new test files.
- Source commit: 381f2151b456cadc46ce007f6f2f099ce5fcb8f7.
- [ ] Focused Parser tests and full hosted CI on the exact source SHA must pass.
- Status: IMPLEMENTED — ACCEPTANCE PENDING CI.


### CI #3815 initial findings
- [ ] gofmt failed due redundant blank lines before the newly appended top-level test declaration; source correction is deferred until this run reaches terminal state.
- [x] Lexer and Parser coverage collection and both 100.0% coverage gates passed.
- [ ] Full `go test ./...` was skipped because gofmt failed.
- [ ] Race detector reported failure; exact diagnostics must be retrieved and investigated after workflow completion.
- [x] Lexer Fuzz passed; Parser source Fuzz is running, remaining Fuzz/Vet/diagnostics pending.
- Status remains IMPLEMENTED — ACCEPTANCE PENDING.


### CI #3815 diagnosis and remediation
- [x] Retrieved full hosted job logs: 154 test failures were caused by test fixture construction, not production code.
- [x] Confirmed zero `WARNING: DATA RACE` diagnostics; Race step failed because the same failing Parser tests ran under `-race`.
- [x] Identified that appended CRLF/trailing text was consumed as missing binary payload/header bytes for fixed-width primitives; short declared string lengths were also accidentally satisfied by the suffix.
- [x] Updated truncated fixed-width cases to end at EOF; retained suffix only for invalid representations/values or declared string lengths (250/65535) that remain incomplete after suffix bytes.
- [x] Removed redundant blank lines before the test declaration.
- [x] Corrections committed in source SHA b913c798de52b3b4e0218e749ef2d64f7616ed72.
- [ ] Replacement CI must pass full tests and all quality gates.


### CI #3816 progress
- [ ] gofmt still failed; exact remaining mismatch is the malformedCase struct field alignment (`message   string` should be gofmt-aligned with the other fields).
- [ ] Standard `go test ./...` skipped due gofmt failure.
- [x] Race detector passed, confirming the corrected 84-case test matrix now passes under `-race`.
- [x] Lexer grammar Fuzz passed.
- [ ] Parser source Fuzz is running; Parser token Fuzz, Vet, and diagnostics pending.


### CI #3816 final remediation
- [x] CI #3816 completed with gofmt as its only failed gate; standard tests were skipped.
- [x] Race detector passed, all three Fuzz targets passed, Vet passed, and diagnostics upload passed.
- [x] Corrected the remaining gofmt field alignment (`message  string`) in source commit d1a86a4aaabeec4dc0d97b6bced9ff84f6db8b47.
- [ ] Replacement CI must pass gofmt and the standard full test step on the corrected SHA.


### CI #3817 final formatting diagnosis
- [x] CI #3817 again had gofmt as the only failing gate; Race, all three Fuzz targets, Vet, and diagnostics upload passed.
- [x] Exact local gofmt reproduction showed the `name` and `raw` fields each needed one additional alignment space; `message` was already aligned.
- [x] Corrected the full struct alignment in source commit 0533c69383ff72ebd4f0a3dbca29e6904ba62789.
- [ ] Replacement CI must pass gofmt and the standard full test step.


### CI #3818 progress
- [x] CI #3818 checks out corrected source SHA 0533c69383ff72ebd4f0a3dbca29e6904ba62789.
- [x] gofmt passed.
- [x] Full `go test ./...` passed; all 84 malformed primitive ParseSource cases pass.
- [ ] Lexer/Parser coverage enforcement, Race, three Fuzz targets, Vet, and diagnostics are running/pending.
- Status remains IMPLEMENTED — ACCEPTANCE PENDING.


### CI #3818 additional gates
- [x] Lexer and Parser coverage collection completed.
- [x] Both 100.0% statement coverage enforcement gates passed.
- [x] Coverage reports uploaded.
- [ ] Race, three Fuzz targets, Vet, and diagnostics remain pending.


### CI #3818 additional gates
- [x] Race detector passed.
- [x] Lexer grammar Fuzz passed.
- [ ] Parser source Fuzz, Parser arbitrary-token-stream Fuzz, Vet, and diagnostics remain pending.


### Final acceptance — CI #3818
- [x] CI #3818 / run 50680204569 completed SUCCESS on exact source SHA 0533c69383ff72ebd4f0a3dbca29e6904ba62789.
- [x] gofmt passed.
- [x] Full `go test ./...` passed, including all 84 malformed primitive ParseSource combinations.
- [x] Lexer and Parser statement coverage enforcement passed at 100.0% each.
- [x] Race detector passed.
- [x] Lexer grammar Fuzz passed.
- [x] Parser source grammar Fuzz passed.
- [x] Parser arbitrary-token-stream Fuzz passed.
- [x] `go vet ./...` passed.
- [x] Coverage and test/race diagnostic artifacts uploaded successfully.
- Status: COMPLETED.
