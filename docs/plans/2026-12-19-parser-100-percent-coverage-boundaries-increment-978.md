# Increment 978 — close Parser 100% statement coverage gaps

- [x] Add one consolidated Parser boundary test covering the three zero-count blocks identified by the uploaded CI coverage profile.
- [x] Exercise `parseObject` directly with a reversed token source span.
- [x] Exercise `parseComposite` directly with a reversed opening-token source span.
- [x] Exercise `parseDictionary` directly with a reversed opening-token source span.
- [x] Assert each internal entry point returns a positioned `SyntaxError` without advancing the cursor or changing nesting depth.
- [x] Keep the test in `parser/parser_test.go`; do not add a new test file.
- [ ] Inspect fresh Go CI #2990 and Runner Diagnostic #2604; distinguish remaining test failures from coverage-only failures.
- [ ] Re-run current-HEAD CI and confirm Parser statement coverage reaches 100% before marking complete.
- [x] Keep invalid composite kind and closing-token subtests inside the grouped test function; corrected the initial placement before verification.

## Evidence

The uploaded Parser coverage profile from Go CI #2986 contains exactly three zero-count blocks in `parser/parser.go`:
- `parseObject`: source-span rejection before dispatch.
- `parseComposite`: opening-token source-span rejection.
- `parseDictionary`: opening-token source-span rejection.

These are intentional internal defensive guards bypassed by the public `Parse()` preflight, so direct same-package tests are the correct way to cover them.

## Verification

Boundary regression committed in `79ce926`. Go CI #2990 and Runner Diagnostic #2604 are still queued; fresh CI for the boundary-test commit is pending.


## Additional defensive branches

- `53fe6b51`: extended the same grouped boundary test with invalid composite node-kind and invalid closing-token cases. Both assert a positioned SyntaxError and unchanged cursor/depth.
- [ ] Current-HEAD Go CI #2993 / Runner Diagnostic #2607 remain pending; no fresh coverage result yet.


## Latest correction

- `c31689a0`: moved the two additional composite-guard subtests inside `TestParserInternalEntryPointsRejectInvalidSourceSpans`; the preceding edit had placed them outside the function. The corrected source was fetched back from `main` and the function structure inspected. No local Go test has been run in this environment.
