# Increment 1057 — composite entry-guard state preservation

Date: 2026-12-20
Branch: `main`
Base: `2921f2f18540ca1de4491a32b4ed6f77903b9cdb`

## Goal

Verify that `parseComposite` rejects invalid node kinds, invalid closing-token contracts, mismatched openers, and depth-limit entry without mutating a caller's already-advanced cursor or non-zero nesting depth.

## Checklist

- [x] Archive this plan before implementation.
- [x] Added a table-driven entry-guard regression test to `parser/parser_test.go`.
- [x] Asserted expected SyntaxError messages/positions and preservation of cursor 1 plus the non-zero caller depth across all four guards.
- [x] Rechecked the latest runs: Go CI #3153 (50521375356) is pending with no jobs; Runner Diagnostic #2768 (50521375361) is queued with no steps/logs.
- [x] Updated plan, development plan, status, and log.

## Guardrails

- No production change unless the test exposes a defect.
- Keep all Parser tests in the existing consolidated test file.
- CI queue/cancellation is not a test pass; report validation honestly.
