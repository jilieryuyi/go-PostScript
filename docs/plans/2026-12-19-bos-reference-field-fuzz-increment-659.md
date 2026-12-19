# Increment 659 — BOS reference-field fuzz invariants

- Date: 2026-12-19
- Branch: `main`
- Status: Planned; implementation pending
- Module: `lexer`
- Scope: add a focused Go fuzz target for BOS name/string/array reference fields and verify malformed or valid field combinations never panic.
- Test placement: extend the existing `lexer/lexer_test.go`; do not add a new test file.
- Production changes: only if fuzz-oriented deterministic seeds expose a concrete decoder defect.
- Acceptance criteria:
  - [ ] Fuzz name, string, and array-reference type/length/offset fields.
  - [ ] Exercise BOS encodings 128–131 and normal/extended headers.
  - [ ] Keep generated payload sizes bounded and deterministic from fuzz inputs.
  - [ ] Assert the lexer never panics for any generated input.
  - [ ] Seed valid, empty, out-of-range, unaligned, and record-overlap cases.
  - [ ] Keep the fuzz target with the existing lexer tests; no extra test file.
  - [ ] Update this plan, `DEVELOPMENT_PLAN.md`, `DEVELOPMENT_STATUS.md`, and `docs/DEVELOPMENT_LOG.md`.
  - [ ] Record actual formatting/test/fuzz/coverage execution; do not claim unrun checks passed.
- CI policy: CI/runner failures do not block subsequent independent increments.
