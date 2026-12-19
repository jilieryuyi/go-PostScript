# Increment 1054 — BOS source-span preflight side-effect guard

Date: 2026-12-20
Branch: `main`
Base: `b23d24a5b7ae05ae12002132cd5686b5d2387f4a`

## Goal

Verify through the public Parse path that a BOS declared-size/source-span mismatch is rejected before Resolver callbacks and leaves parser state untouched.

## Checklist

- [x] Archive this plan before implementation.
- [ ] Add one integration test to `parser/parser_test.go` beside BOS preflight side-effect tests.
- [ ] Assert SyntaxError type, diagnostic, and token position.
- [ ] Assert Resolver is never called and Parser cursor/depth remain at entry state.
- [ ] Recheck Go CI #3149 and Runner Diagnostic #2763; capture logs if available.
- [ ] Update plan, development plan, status, and log.

## Guardrails

- No production change unless the test exposes a defect.
- Keep Parser tests consolidated; no new test file.
- Do not claim tests or coverage passed without fresh execution evidence.
