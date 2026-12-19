# Increment 679 — Shared BOS sentinel, boolean, and unsupported-type isolation fuzz

- Date: 2026-12-19
- Branch: `main`
- Status: Planned
- Module: `parser`
- Goal: extend shared malformed BOS leaf error-path isolation to remaining distinct validation branches not selected in increment 678.
- Existing tests already exercise individual malformed records. This increment adds graph-level fuzz coverage where two roots converge on one invalid leaf.
- Test placement: append to existing `parser/parser_test.go`; do not create a new test file.
- Cases: null/mark payload and length metadata, boolean payload/length metadata, encoded system-name sentinel metadata, and unsupported object type.
- Acceptance:
  - [ ] Bounded fuzz selector covers each case with deterministic seeds.
  - [ ] Assert exact SyntaxError message and source position for both converging roots.
  - [ ] Preserve caller-owned true/false path marks on failure and retry.
  - [ ] Parse an independent valid sibling after failures.
  - [ ] Verify deterministic retry.
  - [ ] Keep tests in the existing parser test file; no production changes unless a real defect is found.
  - [ ] Update plan, development log, and status.
  - [ ] Record local/CI execution accurately; CI failure or absence does not block continued work.
