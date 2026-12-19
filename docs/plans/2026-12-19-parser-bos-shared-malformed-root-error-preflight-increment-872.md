# Increment 872 — Stable shared malformed root errors before Resolver side effects

Date: 2026 12 19  
Branch: main  
Status: **Implementation complete; runtime validation pending**

## Goal
Strengthen BOS error determinism when distinct top level roots reach the same malformed shared object. Verify identical SyntaxError type/message/source position across entry roots, and ensure Parser wide preflight suppresses callbacks for earlier valid encoded names.

## Plan
  [x] Archive this plan before implementation.
  [ ] Extend the existing shared malformed leaf test with exact SyntaxError message and Position checks for each root entry.
  [ ] Add a Parser level BOS case with an earlier valid Type 3 encoded name and two roots sharing one malformed Type 1 leaf.
  [ ] Assert no Resolver callback, no partial Program, and unchanged Parser cursor/depth on preflight failure.
  [ ] Assert repeated Parse returns the cached error and still does not invoke Resolver.
  [ ] Keep all tests grouped in parser/parser_test.go; do not add a new test file.
- [ ] Update cumulative plan/status/log and inspect CI runner diagnostics.
- [ ] Report gofmt/runtime validation accurately; infrastructure failures do not block progress.

## Acceptance
- Each root entry reports the same typed syntax failure and source position for the shared malformed leaf.
- Parser preflight rejects the malformed graph before any Resolver side effect.
- Failure state and Parse error caching remain stable.
