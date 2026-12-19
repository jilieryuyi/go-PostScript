# Increment 843 — BOS object/data region boundary fuzzing

Date: 2026-12-19  
Branch: `main`  
Status: **In progress**

## Goal
Strengthen tests for the boundary between BOS object records and referenced string data, including alignment, record-area extent, and truncated payload combinations.

## Plan
- [ ] Archive this plan before implementation.
- [ ] Add `FuzzBOSObjectAndStringDataRegionBoundaries` to the existing `lexer/lexer_test.go`.
- [ ] Generate bounded object tables with multiple string records and arbitrary string-data bytes.
- [ ] Exercise exact aligned data boundaries, extra record-sized prefixes, overlapping/shared string ranges, exact-end and out-of-range references.
- [ ] Include empty-string offsets that must be ignored and unaligned minimum data offsets that must be rejected.
- [ ] For successful decodes, assert object count, record-region alignment, and exact string bytes.
- [ ] Keep all related tests in the existing Lexer test file.
- [ ] Run gofmt, focused fuzz, `go test ./...`, race, vet, and Lexer/Parser coverage when runtime access is available.
- [ ] Update the four development records and record actual validation status.

## Acceptance
- Arbitrary data-region descriptors never panic.
- Successful string references match their exact source slices.
- The object-record region ends at an aligned boundary and contains only complete records.
- Empty strings do not influence the data-region boundary.
