# Increment 1316 — Recovery after unsupported binary markers

- Date: 2026-12-20
- Branch: main
- Workstream: PS-001 — Lexer and structural parser
- Status: regression coverage committed; execution pending

## Review
The existing unsupported/unassigned binary introducer matrix (147–159) checked error diagnostics and equality between All() and Next(), but did not check what bytes remained available to the next scan. The matrix has been extended in place.

## Changes
- [x] Append a valid integer 42 to each type 147–159 malformed input.
- [x] Preserve assertions for equal All()/Next() first LexError values and correct unsupported/truncated/unassigned classification.
- [x] Verify the next Next() call recovers integer 42 at byte offsets 1..3 and the following call returns EOF.
- [x] Type 149's two trailing bytes remain an incomplete homogeneous-array header; the decoder must leave them untouched on truncation.
- [x] Keep coverage in lexer/lexer_test.go; no new test file.
- [ ] Run gofmt and focused Lexer test.
- [ ] Run go test ./..., race, vet, fuzz, and Parser/Lexer coverage.
- [ ] Confirm CI execution and repair demonstrated failures.

## Validation
Test commit: dcc1846517d1409de84e602c382461cc0c7c53a1.
No local Go execution is available; no test pass is claimed. Go CI #3475 (`50580060609`) for the previous increment remains queued without logs. No workflow run was returned for this increment's test commit at archive time.

## Acceptance
Every unsupported/unassigned introducer in the covered range reports its expected first error without consuming the subsequent valid integer, and scanning reaches EOF normally.
