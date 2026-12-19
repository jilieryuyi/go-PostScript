# Increment 840 — BOS scalar object field invariants

Date: 2026-12-19  
Branch: `main`  
Status: **Implementation complete; runtime validation pending**

## Goal
Fuzz the BOS scalar object encodings and enforce the reserved-field invariants for null, integer, real, boolean, and mark records.

## Plan
- [x] Archive this plan before implementation.
- [x] Add `FuzzBOSScalarObjectFieldInvariants` to the existing `lexer/lexer_test.go`.
- [x] Vary object type, executable bit, length, value bits, token type, and byte order.
- [x] Check accepted/rejected combinations against the documented decoder constraints.
- [x] For successful records, assert exact semantic values and executable/type metadata.
- [x] Include signed integer extrema, boolean domain edges, IEEE special-value bit patterns, and fixed-point scales 1–31.
- [x] Keep all related tests in the existing Lexer test file.
- [ ] Run gofmt, focused fuzz, `go test ./...`, race, vet, and Lexer/Parser coverage when runtime access is available.
- [ ] Update the four development records and record actual validation status.

## Acceptance
- Null and mark accept only zero length/value fields.
- Integer accepts only zero length and preserves signed 32-bit interpretation.
- Boolean accepts only zero length and values 0 or 1.
- Real accepts scale 0–31, including IEEE-754 payloads at scale zero.
- Arbitrary fuzz input never panics.
