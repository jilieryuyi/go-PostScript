

### Increment 95 — nested shared-cycle graph

- Added a diamond-shaped BOS graph: two branches share a nested array containing a back-edge cycle and a scalar leaf.
- Asserted both branches independently materialize the complete nested subgraph, close the cycle finitely, and do not alias mutable AST leaves.
- Test commit: `40094c64fec601ca659cb27dcb7f7ad6cf479560`; plan: `docs/plans/2026-12-18-parser-coverage-increment-95.md`.
- Test execution and Lexer/Parser coverprofiles remain pending; 100.0% statement coverage is not yet measured or accepted.
