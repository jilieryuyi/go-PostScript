

## Increment 1374 — ASCII85 decoded-capacity integer overflow guard
- [x] Identified unchecked integer arithmetic in the ASCII85 output capacity estimate after the zero-shorthand capacity fix.
- [ ] Implement overflow-safe capacity calculation and return LexError for unrepresentable output size.
- [ ] Add synthetic boundary regressions in the existing Lexer test module; no new test file.
- [ ] Hosted CI validation pending; do not claim test or coverage success until all gates complete.
- Plan: `docs/plans/2026-12-20-ascii85-capacity-overflow-guard-increment-1374.md`.
