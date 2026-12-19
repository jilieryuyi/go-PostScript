# Increment 1057 — composite entry-guard state preservation

Date: 2026-12-20
Branch: `main`
Base: `2921f2f18540ca1de4491a32b4ed6f77903b9cdb`

## Goal

Verify that `parseComposite` rejects invalid node kinds, invalid closing-token contracts, mismatched openers, and depth-limit entry without mutating a caller's already-advanced cursor or non-zero nesting depth.

## Checklist

- [x] Archive this plan before implementation.
- [ ] Add a table-driven entry-guard regression test to `parser/parser_test.go`.
- [ ] Assert each guard reports its expected SyntaxError and preserves the non-zero entry cursor/depth.
- [ ] Recheck the latest Go CI and Runner Diagnostic runs; capture logs if available.
- [ ] Update plan, development plan, status, and log.

## Guardrails

- No production change unless the test exposes a defect.
- Keep all Parser tests in the existing consolidated test file.
- CI queue/cancellation is not a test pass; report validation honestly.
