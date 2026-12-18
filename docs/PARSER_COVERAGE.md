

### Increment 95 — nested shared-cycle graph

- Added a diamond-shaped BOS graph: two branches share a nested array containing a back-edge cycle and a scalar leaf.
- Asserted both branches independently materialize the complete nested subgraph, close the cycle finitely, and do not alias mutable AST leaves.
- Test commit: `40094c64fec601ca659cb27dcb7f7ad6cf479560`; plan: `docs/plans/2026-12-18-parser-coverage-increment-95.md`.
- Test execution and Lexer/Parser coverprofiles remain pending; 100.0% statement coverage is not yet measured or accepted.


### Increment 95 — exact CI evidence

- Go CI Run `50287708645` (#1609), Job `155109744936`: failure; Jobs API returned `steps=null`, `logs_url=null`; separate steps query returned an empty list.
- Runner Diagnostic Run `50287708633` (#1223), Job `155109744364`: failure; Jobs API returned `steps=null`, `logs_url=null`; separate steps query returned an empty list.
- No Go test output or coverage artifact is available. The regression remains execution-unverified; Parser/Lexer 100.0% statement coverage remains unmeasured and unaccepted.
