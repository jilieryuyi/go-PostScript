# Increment 614 — parser non-positive depth fallback contract

- Date: 2026-12-19
- Branch: main
- Status: Planned
- Module: parser
- Scope: lock down NewWithMaxDepth behavior for zero and negative limits, including the documented safe default and ordinary nested parsing.
- Test placement: extend parser/parser_test.go; do not add a test file.
- Production changes: only if the focused contract test exposes a mismatch.
- Acceptance criteria:
  - [ ] Verify zero and negative limits both use the documented default depth.
  - [ ] Verify a source nested deeper than the caller's non-positive value but within the default parses.
  - [ ] Verify the actual default boundary still rejects nesting beyond 256.
  - [ ] Keep parser tests together in parser/parser_test.go.
  - [ ] Record formatting, tests, and CI results honestly; CI failure does not block the next increment.
