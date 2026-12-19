# Increment 842 — BOS name/string reference boundary fuzzing

Date: 2026-12-19  
Branch: `main`  
Status: **Implementation complete; runtime validation pending**

## Goal
Extend coverage of name, immediately evaluated name, and string references into the BOS data area, including empty encodings, system-name indexes, overlapping/shared ranges, and malformed boundaries.

## Plan
- [x] Archive this plan before implementation.
- [x] Add `FuzzBOSNameAndStringReferenceBoundaries` to the existing `lexer/lexer_test.go`.
- [x] Generate two BOS name/string records with bounded arbitrary data bytes.
- [x] Cover name types 3 and 6, string type 5, empty strings, reserved name lengths, and system-name index encoding (-1).
- [x] Exercise shared/overlapping ranges, exact-end ranges, unaligned offsets, out-of-range offsets, and length overflow candidates.
- [x] For successful decodes, verify exact source bytes or encoded system-name index values.
- [x] Keep related tests grouped in the existing Lexer test file.
- [ ] Run gofmt, focused fuzz, `go test ./...`, race, vet, and Lexer/Parser coverage when runtime access is available.
- [ ] Update the four development records and record actual validation status.

## Acceptance
- No panic for arbitrary offsets, lengths, and data.
- Successful ordinary references decode to exact byte strings.
- Empty strings disregard their value field; reserved name length zero is rejected.
- System-name index encoding remains distinct from ordinary byte offsets.
