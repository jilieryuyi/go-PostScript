# Increment 835 — Binary token truncation and bounds fuzzing

Date: 2026-12-19  
Branch: `main`  
Status: **Implementation complete; runtime validation pending**

## Goal

Exercise every assigned and unassigned binary token introducer with systematically truncated payloads. Verify malformed lengths never panic, source positions remain bounded, and successful tokens preserve exact source spans.

## Plan

- [x] Archive this plan before implementation.
- [x] Add `FuzzLexerBinaryTokenTruncationAndBounds` to the existing `lexer/lexer_test.go`; do not create a new test file.
- [x] Iterate all binary introducers 128–159 and every prefix of fuzz-provided payload bytes (bounded to a practical size).
- [x] Assert errors are typed `*LexError` values with valid start positions.
- [x] Assert successful tokens have valid monotonic spans and source text matching the consumed byte slice.
- [x] Assert lexer offset and line/column state remain within valid bounds after both success and failure.
- [ ] Run gofmt, focused fuzz seeds, `go test ./...`, race, vet, and independent Lexer/Parser coverage where executable runtime is available.
- [x] Update development plan, status, log, and coverage records with actual outcomes only.

## Acceptance

- All 32 binary introducer values are exercised against truncation boundaries.
- No panic, out-of-range source span, or invalid lexer state occurs.
- Tests remain grouped in `lexer/lexer_test.go`.
