# Increment 1216 — Final extended BOS header fixture correction

- Branch: `main`
- Status: Final fixture correction committed; CI #3324 pending
- Scope: Close the last remaining extended-header offset in the Lexer test suite.

## Plan
- [x] Re-scan the full Lexer test source for any remaining byte-range `[1:3]` in BOS extended-header construction.
- [x] Find the final helper in `TestLexBOSExtendedTotalLengthPayloadBoundaries` using `putU16(header[1:3], 1)`.
- [x] Correct it to `putU16(header[2:4], 1)`, matching the extended BOS header format.
- [x] Confirm no remaining `[1:3]` slices exist in `lexer/lexer_test.go`.
- [x] Commit directly to `main`.
- [ ] Verify CI #3324 formatting, Lexer tests, BOS boundary cases, and full suite.
- [ ] Verify Lexer/Parser 100.0% statement coverage, race, fuzz, and vet.

## Context
- CI #3308's BOS boundary failures revealed several test helpers had put the extended top-level count in the wrong byte range. Increment 1214 corrected all direct `PutUint16` uses and the fuzz builder.
- A final search found one helper using a wrapper `putU16` function, which was not matched by the earlier direct-call audit. This increment corrects that last occurrence.
- CI #3323 was cancelled by the next source push before it produced validation results; CI #3324 is the current run.

## Validation
- [x] No remaining `[1:3]` header slices in the Lexer test file.
- [ ] CI #3324 pending; no pass claim.
