# Increment 864 — Resolver semantics for shared BOS references

Date: 2026-12-19  
Branch: `main`  
Status: **Plan archived; implementation in progress; runtime validation pending**

## Goal
Honor the parser integration contract that resolver callbacks are per expanded occurrence, including when multiple Type 9 paths reference the same physical Type 3/6 BOS record. Preserve the lexer-level resolver API's physical-record decoding semantics.

## Plan
- [x] Archive this plan before implementation.
- [ ] Inspect existing resolver integration tests and the Parser construction path.
- [ ] Route `ParseSourceWithSystemNameResolver` through unresolved lexer descriptors and retain the resolver in the Parser.
- [ ] Resolve encoded Type 3/6 names when each BOS AST occurrence is materialized, including repeated shared references.
- [ ] Preserve Type 3 literal/executable attributes and Type 6 immediately-evaluated semantics.
- [ ] Preserve undefined-name failure behavior and diagnostics as closely as possible.
- [ ] Extend the existing shared-reference parser test; do not add a test file.
- [ ] Update cumulative plan, status, and development log.
- [ ] Run gofmt/tests if repository execution is available; report actual validation.

## Acceptance
- A shared physical Type 3/6 record referenced by two paths invokes the Parser resolver once per expanded occurrence.
- Distinct physical records with the same index continue to resolve independently.
- Type 3 literal/executable and Type 6 immediate semantics remain intact.
- Direct Lexer resolver behavior remains unchanged.
- Runtime validation is not overstated.
