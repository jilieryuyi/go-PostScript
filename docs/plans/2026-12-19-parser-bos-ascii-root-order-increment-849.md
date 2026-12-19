# Increment 849 — BOS and ASCII top-level root interleaving

Date: 2026-12-19  
Branch: `main`  
Status: **Implementation complete; runtime validation pending**

## Goal
Add a source-level regression test for a Binary Object Sequence (BOS) between ordinary PostScript roots. Confirm BOS expansion stays in its source order, retains the BOS source anchor, and does not shift the following ASCII token's byte/line/column position.

## Plan
- [x] Archive this plan before implementation.
- [x] Add one integration test to existing `parser/parser_test.go`; do not add a test file.
- [x] Build a minimal valid BOS integer root between two ASCII roots.
- [x] Assert top-level root order and BOS expansion semantics.
- [x] Assert BOS root source anchor and following ASCII token's exact source span.
- [x] Incrementally updated `DEVELOPMENT_PLAN.md` and `DEVELOPMENT_STATUS.md`.
- [ ] Report formatting/test/CI checks only when actually observed.

## Acceptance
- AST order is ASCII integer, BOS array root, ASCII literal name.
- BOS child retains the BOS envelope's source start.
- The post-BOS root's byte offset and line/column match the original byte stream.
- Test remains in the existing Parser test file.
