# Increment 850 — multiple BOS envelopes interleaved with ASCII roots

Date: 2026-12-19  
Branch: `main`  
Status: **Implementation complete; runtime validation pending**

## Goal
Add a deterministic source-level regression test for multiple independent BOS envelopes interleaved with ordinary ASCII roots. Confirm each envelope expands in place, later roots retain order, and source positions advance across opaque binary payload bytes.

## Plan
- [x] Archive this plan before implementation.
- [x] Add one test to existing `parser/parser_test.go`; no new test file.
- [x] Construct two valid one-record BOS envelopes with distinct integer values.
- [x] Interleave the envelopes with ASCII integer and literal-name roots.
- [x] Assert all five AST roots and both BOS envelope source anchors.
- [x] Assert the final ASCII token's byte offset and line/column after binary payloads.
- [x] Incrementally updated `DEVELOPMENT_PLAN.md` and `DEVELOPMENT_STATUS.md`.
- [ ] Report runtime/CI validation only when observed.

## Acceptance
- AST root order is integer, BOS integer, literal name, BOS integer, integer.
- Both BOS roots are anchored at their respective envelope starts.
- The final ASCII token position reflects every preceding binary byte.
- Test remains grouped in `parser/parser_test.go`.
