# Increment 834 — Opaque binary payload CRLF boundary fuzzing

Date: 2026-12-19  
Branch: `main`  
Status: **In progress**

## Goal

Verify that `Lexer.advanceOpaque` preserves exact byte offsets and physical line/column accounting when opaque binary payload boundaries split CRLF pairs.

## Plan

- [ ] Archive this plan before implementation.
- [ ] Add `FuzzLexerAdvanceOpaqueCRLFBoundarySplits` to the existing `lexer/lexer_test.go`; do not create a new test file.
- [ ] Generate arbitrary byte streams and test every split position, including boundaries immediately before and after CR and LF.
- [ ] Compare the split-consumption result against an independent byte-oriented CRLF reference model.
- [ ] Assert exact offset, line, column, and pendingCR state after the first segment and after the remaining segment.
- [ ] Run gofmt, focused fuzz seeds, `go test ./...`, race, vet, and Lexer/Parser coverage where an executable Go environment is available.
- [ ] Update development plan, status, log, and coverage records with actual outcomes only.

## Acceptance

- Splitting opaque consumption at any byte boundary yields the same final position as consuming the full payload at once.
- A CRLF pair split across the boundary increments the line exactly once.
- Tests remain grouped in `lexer/lexer_test.go`.
