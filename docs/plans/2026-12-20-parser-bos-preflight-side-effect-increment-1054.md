# Increment 1054 — BOS source-span preflight side-effect guard

Date: 2026-12-20
Branch: `main`
Base: `b23d24a5b7ae05ae12002132cd5686b5d2387f4a`

## Goal

Verify through the public Parse path that a BOS declared-size/source-span mismatch is rejected before Resolver callbacks and leaves parser state untouched.

## Checklist

- [x] Archive this plan before implementation.
- [x] Added one integration test to `parser/parser_test.go` beside BOS preflight side-effect tests.
- [x] Asserted SyntaxError type, declared-size/source-span diagnostic, and token position.
- [x] Asserted Resolver is never called, Parser cursor/depth remain at entry state, and the failure is cached on repeated Parse.
- [x] Rechecked Go CI #3149 and Runner Diagnostic #2763; both remain pending/queued without runnable job logs.
- [x] Updated plan, development plan, status, and log.

## Guardrails

- No production change unless the test exposes a defect.
- Keep Parser tests consolidated; no new test file.
- Do not claim tests or coverage passed without fresh execution evidence.
