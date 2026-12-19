# Increment 839 — BOS array graph and cyclic-reference fuzzing

Date: 2026-12-19  
Branch: `main`  
Status: **In progress**

## Goal

Exercise BOS array references as a flat object graph, including self-reference, mutual cycles, nested arrays, shared subranges, empty arrays, and invalid boundary ranges.

## Plan

- [ ] Archive this plan before implementation.
- [ ] Add `FuzzBOSArrayReferenceGraphBoundaries` to the existing `lexer/lexer_test.go`; do not create a new test file.
- [ ] Generate bounded BOS object-record payloads containing multiple array and scalar records.
- [ ] Seed self-reference, two-node mutual cycle, nested array, shared subrange, empty array, last-record reference, and out-of-range reference cases.
- [ ] For successful decodes, verify every reference is represented as a flat `BinaryArrayReference` and stays within the decoded object-record region.
- [ ] Verify array graph relationships remain representable without recursive expansion or stack traversal.
- [ ] Run gofmt, focused fuzz, `go test ./...`, race, vet, and independent Lexer/Parser coverage when runtime is available.
- [ ] Update the four development records and mark implementation items complete with actual validation state.

## Acceptance

- No panic for arbitrary array offsets and lengths.
- Valid cyclic/shared/nested references remain representable as flat object references.
- Invalid alignment and out-of-range references are rejected.
- Tests remain grouped in `lexer/lexer_test.go`.
