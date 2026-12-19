# Increment 1021 — Consecutive top-level closers across newline styles

Date: 2026-12-20
Branch: `main`
Base: `87eff7d04cb0f2c3bae3c842e6dc21b69298425b`

## Goal
Strengthen first-error boundary coverage when valid roots are followed by comment-separated consecutive unexpected closers. Ensure CRLF, CR, and LF all preserve the first offending closer's location and leave later closers unconsumed.

## Scope
- Extend the existing `TestParseFirstOfConsecutiveExtraClosersWinsAfterValidRoots` table.
- Distribute CRLF, CR, and LF endings across the Array, Procedure, and Dictionary cases.
- Preserve assertions for exact error text/position, cursor at first invalid token, depth zero, and cached repeated Parse failure.
- Keep all tests in `parser/parser_test.go`; no new test file or production change absent a demonstrated defect.

## Checklist
- [x] Inspect current main, existing consecutive-closer tests, and prior increment CI state.
- [x] Archive this plan before implementation.
- [ ] Update table fixtures to cover CRLF, CR, and LF.
- [ ] Run gofmt and executable tests where available; report unavailable checks honestly.
- [x] Inspect CI: CI for test commit `d09fdc69afaed4fcc40ad93c85f6edd928c68d1f`: Go CI #3087 (`50512718266`) is pending with zero jobs allocated; Runner Diagnostic #2701 (`50512718251`) is queued with one queued job and no logs/steps. Combined status has no entries. No executable test output is available; no pass is claimed.
- [x] Update development plan, status, and this plan.
