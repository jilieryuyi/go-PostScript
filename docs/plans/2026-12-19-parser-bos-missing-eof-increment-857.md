# Increment 857 — BOS success followed by missing EOF boundary

Date: 2026-12-19  
Branch: `main`  
Status: **Plan archived; implementation in progress; runtime validation pending**

## Goal
Cover the top-level stream boundary after a valid Binary Object Sequence (BOS) token. A BOS root may parse successfully and advance the cursor, but a truncated token stream without EOF must fail with the end position of the final token. The failure must be cached and stable across repeated Parse calls.

## Plan
- [x] Archive this plan before implementation.
- [ ] Add a deterministic regression to existing `parser/parser_test.go`.
- [ ] Supply one valid BOS sequence token with a single integer object and deliberately omit EOF.
- [ ] Assert nil Program and the exact `token stream is missing EOF` diagnostic at the final token's End position.
- [ ] Assert the cursor is at the end of the token slice and composite depth is zero.
- [ ] Assert repeated Parse returns the identical cached error without changing cursor/depth.
- [ ] Update cumulative development plan, development status, and development log.
- [ ] Run formatting and tests if an execution environment becomes available; report validation honestly.

## Acceptance
- Valid BOS root is accepted before the stream truncation is detected.
- No partial Program is returned.
- Error position equals the last token's End position.
- Parser cursor equals token count; depth is zero.
- Repeated Parse returns the identical cached error and preserves state.
- No new test file is created.
