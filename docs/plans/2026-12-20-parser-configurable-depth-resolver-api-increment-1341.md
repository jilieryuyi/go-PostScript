# Increment 1341 — Configurable Parser depth with system-name Resolver

Date: 2026-12-20
Target branch: `main`
Base: `beea854fe720e760645d9dc50ba729f630765376`

## Rationale

The public API exposed a custom composite-depth constructor and a Resolver constructor, but not their combination. Applications parsing untrusted or deeply nested PostScript with encoded BOS names therefore had to choose between the default depth and Resolver support. Add a combined constructor without changing existing defaults.

## Plan

- [x] Add `NewWithMaxDepthAndSystemNameResolver(tokens, maxDepth, resolver)`.
- [x] Delegate the existing `NewWithSystemNameResolver` to the new constructor, preserving its default depth of 256.
- [x] Add boundary tests proving depth preflight rejects before Resolver side effects and succeeds at the configured limit.
- [x] Keep constructor tests in the existing `parser/parser_test.go`.
- [ ] Run Parser tests, race/vet, and current-source CI; mark validation complete only with evidence.

## Files

- `parser/parser.go`
- `parser/parser_test.go`
- `docs/plans/2026-12-20-parser-configurable-depth-resolver-api-increment-1341.md`
- Development plan/status/log.
