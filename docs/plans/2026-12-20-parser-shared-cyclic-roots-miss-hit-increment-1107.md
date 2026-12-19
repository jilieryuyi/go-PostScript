# Increment 1107 — Shared cyclic BOS roots: repeated name miss then hit

## Goal
Cover the combination of a shared cyclic BOS subgraph, repeated top-level roots, and a same-index Resolver outcome changing from miss to hit. Verify cycle closure expansion is independent per root and does not suppress Resolver calls for ordinary name occurrences.

## Findings
- Existing tests cover shared multiple cycles with Resolver misses, shared cyclic roots with successful outcomes, and same-index miss-then-hit across shared targets at differing depths.
- No direct regression combines a shared cyclic component reached from multiple top-level roots with the same encoded-name index resolving miss on the first root and hit on the second.
- The test should preserve the existing grouped parser test file and require no production change unless it exposes a defect.

## Incremental checklist
- [x] Refresh main HEAD and recent Actions state.
- [x] Inspect shared-cycle, cycle-closure, and same-index miss/hit tests.
- [x] Confirm this combined cycle + per-root Resolver outcome case is not directly covered.
- [x] Archive plan before implementation.
- [ ] Add focused regression to existing `parser/parser_test.go`.
- [ ] Assert callback order, finite cycle closure per root, miss preservation, hit conversion, independent AST storage, Parser state and cached Parse behavior.
- [ ] Recheck CI and inspect runner logs if available; do not claim tests passed without execution evidence.

## Validation baseline
- Branch: `main`.
- Starting HEAD: `59ed78b4dc74306c7999fb7d643aa57ea2d6bc17`.
- Go CI run `50530923755` pending with no jobs; Runner Diagnostic `50530923787` queued without steps/logs.
- Test execution remains unverified.
