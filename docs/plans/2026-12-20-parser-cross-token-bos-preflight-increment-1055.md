# Increment 1055 — Cross-token BOS envelope preflight

Date: 2026-12-20
Branch: `main`
Base: `aeb7a3a155e85c0255f760fd3bd373c59d359b71`

## Goal

Prove that a malformed BOS envelope in a later token is rejected during the whole-stream preflight before a Resolver can observe an earlier valid BOS root.

## Checklist

- [x] Archive this plan before implementation.
- [x] Added a focused integration test to `parser/parser_test.go`.
- [x] Verified the later BOS source-span mismatch diagnostic and exact error position in the test assertions.
- [x] Added assertions for zero Resolver calls, unchanged Parser cursor/depth, and cached failure.
- [x] Rechecked Go CI #3151 (no allocated jobs) and Runner Diagnostic #2765 (queued, no steps/logs).
- [x] Updated plan, development plan, status, and log.

## Guardrails

- No production change unless the test exposes a defect.
- Keep Parser tests in the existing consolidated test file.
- Do not claim tests or coverage passed without fresh execution evidence.
