# Increment 836 — Binary object sequence decoder bounds fuzzing

Date: 2026-12-19  
Branch: `main`  
Status: **In progress**

## Goal

Stress the binary object sequence decoder with arbitrary object-record and string-area bytes. Focus on top-level count/total-size consistency, record/string overlap, array-reference alignment and bounds, and byte-order selection.

## Plan

- [ ] Archive this plan before implementation.
- [ ] Add `FuzzDecodeBinaryObjectSequenceBounds` to the existing `lexer/lexer_test.go`; do not create a new test file.
- [ ] Fuzz token type, top-level count, header size, and arbitrary payload bytes with a strict payload cap.
- [ ] Exercise both byte orders and native-real variants while keeping the byte-order argument consistent with the token type.
- [ ] For successful decodes, assert sequence metadata, top-level bounds, and every array reference range.
- [ ] Let Go fuzzing detect panics; ensure seeds cover short headers, partial records, invalid offsets, overlapping record/string areas, and valid minimal records.
- [ ] Run gofmt, focused fuzz seeds, `go test ./...`, race, vet, and independent Lexer/Parser coverage where executable runtime is available.
- [ ] Update development plan, status, log, and coverage records with actual outcomes only.

## Acceptance

- Arbitrary payloads and metadata combinations do not panic or produce out-of-range object references.
- Valid decoded object sequences satisfy structural invariants.
- Tests remain grouped in `lexer/lexer_test.go`.
