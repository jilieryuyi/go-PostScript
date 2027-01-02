# Increment 838 — BOS shared and overlapping string-area fuzzing

Date: 2026-12-19  
Branch: `main`  
Status: **Implementation complete; runtime validation pending**

## Goal

Exercise BOS string/name payload references at exact boundaries, including shared offsets, partial overlap, zero-length values, record-area overlap, and alignment.

## Plan

- [x] Archive this plan before implementation.
- [x] Add `FuzzBOSStringAreaReferenceBoundaries` to the existing `lexer/lexer_test.go`; do not create a new test file.
- [x] Generate BOS records with arbitrary string/name offsets and lengths, including shared and partially overlapping ranges.
- [x] Seed exact-end, one-byte-past-end, zero-length string, shared identical ranges, partial overlap, unaligned data boundary, and record-area overlap cases.
- [x] For successful decodes, assert each decoded string/name exactly equals its referenced source slice.
- [x] For rejected decodes, assert only that an error is returned; avoid over-constraining error wording.
- [ ] Run gofmt, focused fuzz, `go test ./...`, race, vet, and independent Lexer/Parser coverage when runtime is available.
- [x] Update the four development records and mark implementation items complete with actual validation state.

## Acceptance

- No panic for arbitrary offsets, lengths, and overlapping ranges.
- Shared and partial-overlap string references decode byte-exactly when structurally valid.
- Invalid offsets, out-of-bounds lengths, and record/string overlap are rejected.
- Tests remain grouped in `lexer/lexer_test.go`.
