# Increment 837 — BOS system-name index and resolver fuzzing

Date: 2026-12-19  
Branch: `main`  
Status: **Implementation complete; runtime validation pending**

## Goal

Exercise BOS system-name records at the full unsigned 32-bit index boundary, including unresolved descriptors, resolver success/failure, literal-name semantics, and executable-name semantics.

## Plan

- [x] Archive this plan before implementation.
- [x] Add `FuzzBOSSystemNameIndexResolution` to the existing `lexer/lexer_test.go`; do not create a new test file.
- [x] Generate Type 3 and Type 6 name records with the reserved system-name length marker and arbitrary uint32 indices.
- [x] Exercise nil resolver, resolver hit, resolver miss, and resolver strings with empty and non-ASCII contents.
- [x] Assert exact preservation of unsigned indices and correct Literal flag when unresolved; assert resolved values and errors when a resolver is supplied.
- [x] Fuzz executable flag independently from name type to verify literal-name semantics.
- [ ] Run gofmt, focused fuzz, `go test ./...`, race, vet, and independent Lexer/Parser coverage when runtime is available.
- [x] Update all four development records and mark implementation items complete with validation status accurately recorded.

## Acceptance

- No panic for arbitrary uint32 system-name indices or resolver outcomes.
- Unresolved references preserve the exact unsigned index and literal metadata.
- Resolver hits return the exact name; misses return a deterministic decoding error.
- Tests stay grouped in `lexer/lexer_test.go`.
