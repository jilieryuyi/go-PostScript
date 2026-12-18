

### Increment 94 — BOS top-level recursion path isolation

- Added a top-level self-cycle followed by a second top-level reference to the same object-table record.
- The second top-level expansion must not inherit a stale cycle marker from the first.
- Test commit: `d2d28d063b42ae7404f6aef8340bd45b3d7bee9a`; plan: `docs/plans/2026-12-18-parser-coverage-increment-94.md`.
- Test execution and Lexer/Parser coverprofiles remain pending; 100.0% statement coverage is not yet measured or accepted.


### Increment 94 — exact CI evidence

- Go CI Run `50287455673` (#1608), Job `155108873706`: failure; Jobs API returned `steps=null`, `logs_url=null`; separate steps query returned an empty list.
- Runner Diagnostic Run `50287455630` (#1222), Job `155108872872`: failure; Jobs API returned `steps=null`, `logs_url=null`; separate steps query returned an empty list.
- No Go test output or coverage artifact is available. The regression remains execution-unverified; Parser/Lexer 100.0% statement coverage remains unmeasured and unaccepted.
