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
