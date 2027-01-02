# Increment 1518 — ParseSource binary reserved-token boundaries

## Goal
Make the public ParseSource contract explicitly distinguish Display PostScript-only encoded user-name tokens (147/148) from unassigned binary token types (150–159), and verify that neither class publishes a partial Program after valid leading roots.

## Specification scope
- PostScript LanguageLevel 2/3 binary token encoding assigns 147/148 to Display PostScript encoded user names; these are not part of the standard Level 2/3 name-table encoding supported by this runtime.
- Binary token types 150–159 are unassigned and must be rejected as lexical syntax errors.
- Keep the runtime's current explicit unsupported behavior for 147/148; do not add Display PostScript user-name tables or imply LanguageLevel 3 requires them.

## Plan
- [ ] Archive this plan before implementation.
- [ ] Replace the misleading ParseSourceEndToEnd subtest name that currently calls type 147 "unassigned".
- [ ] Add a table-driven public ParseSource matrix for 147, 148, and every unassigned type 150–159.
- [ ] For each case, place a valid root before the invalid token and trailing bytes after it; assert nil Program, *lexer.LexError, exact message, and exact error start position.
- [ ] Keep the test in existing parser/parser_test.go; do not add a new test file.
- [ ] Run gofmt and focused Parser tests.
- [ ] Run hosted CI and require full tests, 100% Lexer/Parser statement coverage, Race, all three Fuzz targets, and Vet to pass on the exact source SHA.

## Constraints
- Work only on main.
- Preserve production behavior; this increment is a public API regression-test and classification correction.
- Do not weaken existing assertions or split tests into additional files.

## Baseline
- Previous source SHA: 9770ef253c75f03dcfafa3b6df342f106430144f.
- CI #3806 / run 50677091938 completed successfully on that exact source SHA.
- Increments 1516 and 1517 are completed.

## Status
PLANNED — no implementation changes yet.


## Implementation update
- [x] Replaced the misleading "unassigned binary token" test label for token 147 with a reserved/unassigned classification.
- [x] Added table-driven ParseSource integration coverage for DPS-only tokens 147/148 and every unassigned token 150–159.
- [x] Each case follows a valid integer root and includes trailing bytes; verifies nil Program, *lexer.LexError, exact diagnostic, and exact token-start position.
- [x] Tests remain in parser/parser_test.go; no new test file and no production-code changes.
- Source commit: 79f854f1f4950ac6b67f216ff6a18a4facc375a4.
- [ ] Focused Parser tests and full hosted CI on exact final source SHA must pass.
- Status: IMPLEMENTED — ACCEPTANCE PENDING CI.


### CI run reconciliation
- [x] CI #3807 / run 50677513664 started on the increment source commit 79f854f1f4950ac6b67f216ff6a18a4facc375a4; its full test step was cancelled after a newer main commit arrived, so it is not an acceptance result.
- [x] Newer main commit 1de01fa8d1f3aaae5f26d245fa693d38a1198cb4 includes Increment 1518 and an additional homogeneous-array opaque-CRLF source-position test; its CI #3808 / run 50677537048 is queued.
- [ ] Require CI #3808 to pass all gates on its exact source SHA before completing Increment 1518.


### CI #3808 failure diagnosis and remediation
- [x] Retrieved full hosted job logs for run 50677537048 on source SHA 1de01fa8d1f3aaae5f26d245fa693d38a1198cb4.
- [x] Identified gofmt-only alignment drift in the newly added opaque-payload test struct.
- [x] Identified a compile error in the same test: comparing []byte source slice directly with string token text.
- [x] Corrected gofmt alignment and compared string(got) with array.Token.Text in commit 889cea9db7f06beaa57e4477b0d9673f5c52b159.
- [ ] Replacement CI on corrected main source SHA must pass all gates before Increment 1518 is accepted.
- Status: FIX APPLIED — REPLACEMENT CI PENDING.


### Replacement CI #3810 progress
- [x] CI #3810 / run 50677862710 checks out corrected source SHA 4ab7a35cd6fa3a0c4851bf0a8d777ad33b1c9255.
- [x] gofmt passed.
- [x] Full `go test ./...` passed.
- [ ] Lexer/Parser coverage enforcement, Race, all three Fuzz targets, Vet, and diagnostics are still running/pending.
- Status remains IMPLEMENTED — ACCEPTANCE PENDING.


### CI #3810 additional gates
- [x] Lexer and Parser coverage collection completed successfully.
- [x] Both 100.0% statement coverage enforcement checks passed.
- [x] Race detector passed.
- [ ] Three Fuzz targets, Vet, diagnostics, and workflow terminal success remain pending.


### Final acceptance — CI #3810
- [x] CI #3810 / run 50677862710 completed SUCCESS on source SHA 4ab7a35cd6fa3a0c4851bf0a8d777ad33b1c9255.
- [x] gofmt and `go test ./...` passed.
- [x] Lexer and Parser statement coverage enforcement passed at 100.0% each.
- [x] Race detector passed.
- [x] Lexer grammar Fuzz passed.
- [x] Parser source grammar Fuzz passed.
- [x] Parser arbitrary-token-stream Fuzz passed.
- [x] `go vet ./...` passed.
- [x] Test/race diagnostics and coverage reports uploaded successfully.
- Status: COMPLETED.
