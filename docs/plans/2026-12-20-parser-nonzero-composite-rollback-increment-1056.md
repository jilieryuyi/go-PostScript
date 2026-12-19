# Increment 1056 — non-zero composite entry-state rollback

Date: 2026-12-20
Branch: `main`
Base: `9bfae1e589c760b7c924a9796a447dee89113ffa`

## Goal

Extend composite parser rollback contract coverage beyond top-level zero state: a failed nested composite parse must restore the caller's non-zero cursor and depth, regardless of whether the opener is an Array, Procedure, or Dictionary.

## Checklist

- [x] Archive this plan before implementation.
- [ ] Add a table-driven regression test to `parser/parser_test.go`.
- [ ] Verify the failing diagnostic position, opener cursor, and preserved entry depth for all three composite kinds.
- [ ] Recheck Go CI #3151 and Runner Diagnostic #2766; capture logs if available.
- [ ] Update plan, development plan, status, and log.

## Guardrails

- No production change unless the test exposes a defect.
- Keep Parser tests consolidated in the existing file.
- Distinguish CI queue state from test execution; do not claim unobserved passes.
