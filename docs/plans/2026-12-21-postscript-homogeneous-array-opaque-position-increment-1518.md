# Increment 1518 — Homogeneous-array opaque payload source positions

## Goal
Verify that binary homogeneous-number-array tokens (type 149) preserve source positions when CR, LF, and CRLF bytes occur inside opaque numeric payloads or when a CR at the payload boundary pairs with an ASCII LF after the token.

## Existing coverage audit
- [x] Lexer has generic opaque-payload CRLF accounting and broad binary-token position tests.
- [x] Homogeneous-number-array tests cover numeric representations and ParseSource AST/value/source spans.
- [x] No dedicated homogeneous-array ParseSource test currently combines CR/LF payload bytes with a following ASCII token.
- [ ] Add focused ParseSource cases for CRLF inside payload, bare CR, bare LF, and CR-at-payload-end followed by ASCII LF.
- [ ] Assert token end positions, following token start positions, raw token source bytes, and CRLF single-line accounting.
- [ ] Include nested source context if it adds coverage without duplicating the previous homogeneous-array context matrix.

## Constraints
- Reuse type-149 encoding helpers/patterns from existing tests.
- Keep cases in parser/parser_test.go; no new test file.
- Test-only unless a reproducible source-position defect is found.

## Acceptance criteria
- [ ] Source-position matrix added without duplicate generic opaque-token tests.
- [ ] gofmt and go test ./... pass.
- [ ] Lexer and Parser statement coverage each remain 100%.
- [ ] go test -race ./..., all three configured fuzz targets, and go vet ./... pass.
- [ ] Hosted CI passes on the exact final source SHA.

## Baseline
- Increment 1516 completed with CI #3806 / run 50677091938 passing all gates on source SHA 9770ef253c75f03dcfafa3b6df342f106430144f.
- Main remains the development branch.

## Status
PLANNED — source-position integration plan archived before implementation.


### Implementation and CI remediation
- [x] Added four ParseSource cases: CRLF inside opaque payload, bare CR, bare LF, and CR at payload end paired with following ASCII LF.
- [x] Assertions cover raw bytes, token end, following token start/end, and CRLF accounting.
- [x] CI #3808 found two test-only defects before acceptance: gofmt field alignment and []byte/string comparison.
- [x] Corrected both in commit 889cea9db7f06beaa57e4477b0d9673f5c52b159.
- [ ] Full replacement CI must pass on the corrected source SHA.
- Status: IMPLEMENTED — ACCEPTANCE PENDING CI.


### Replacement CI #3810 progress
- [x] Corrected source SHA 4ab7a35cd6fa3a0c4851bf0a8d777ad33b1c9255 passes gofmt.
- [x] Full `go test ./...` passed, including all four opaque-payload CR/LF ParseSource cases.
- [ ] Coverage gates, Race, Fuzz, Vet, and diagnostics remain pending.
- Status: IMPLEMENTED — ACCEPTANCE PENDING CI.


### CI #3810 additional gates
- [x] Lexer and Parser coverage gates passed at 100.0% each.
- [x] Race detector passed.
- [ ] Three Fuzz targets, Vet, diagnostics, and workflow terminal success remain pending.


### Final acceptance — CI #3810
- [x] CRLF inside payload, bare CR, bare LF, and CR-at-payload-end paired with following ASCII LF verified through ParseSource.
- [x] Raw token bytes, token end positions, following token start/end positions verified.
- [x] CI #3810 / run 50677862710 passed on exact source SHA 4ab7a35cd6fa3a0c4851bf0a8d777ad33b1c9255: gofmt, full tests, 100% Lexer/Parser coverage, Race, all three Fuzz targets, Vet, and diagnostics upload.
- Status: COMPLETED.
