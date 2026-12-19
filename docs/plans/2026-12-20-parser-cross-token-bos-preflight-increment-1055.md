# Increment 1055 — Cross-token BOS envelope preflight

Date: 2026-12-20
Branch: `main`
Base: `aeb7a3a155e85c0255f760fd3bd373c59d359b71`

## Goal

Prove that a malformed BOS envelope in a later token is rejected during the whole-stream preflight before a Resolver can observe an earlier valid BOS root.

## Checklist

- [x] Archive this plan before implementation.
- [ ] Add a focused integration test to `parser/parser_test.go`.
- [ ] Verify the later BOS source-span mismatch and exact error position.
- [ ] Verify zero Resolver calls and unchanged Parser cursor/depth.
- [ ] Recheck Go CI #3151 and Runner Diagnostic #2765; capture logs if available.
- [ ] Update plan, development plan, status, and log.

## Guardrails

- No production change unless the test exposes a defect.
- Keep Parser tests in the existing consolidated test file.
- Do not claim tests or coverage passed without fresh execution evidence.
