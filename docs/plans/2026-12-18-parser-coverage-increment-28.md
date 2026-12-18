# Parser AST composite-depth fuzz invariant increment 28 — 2026-12-18

> Branch: `main`
> Scope: strengthen the existing arbitrary-token-stream fuzz oracle in `parser/parser_test.go`.
> Test organization: modify the existing Parser test file only.

## Work items

| ID | Work item | Status | Acceptance |
| --- | --- | --- | --- |
| P28-01 | Inspect parser depth accounting for ASCII composites, dictionaries, and BOS array references | Completed (static) | Match AST composite nesting to configured maxDepth |
| P28-02 | Extend existing arbitrary-token-stream fuzz validator | Completed (code added) | Track composite depth independently of atom children |
| P28-03 | Preserve current token-kind / AST-shape invariants | Completed | Existing validation remains intact |
| P28-04 | Execute parser tests and fuzz target; produce coverprofile | Pending | Requires actual Go execution |
| P28-05 | Archive plan and update rolling records | Completed | Increment recorded |

## Change

Extended `FuzzParserArbitraryTokenStreams` in the existing `parser/parser_test.go`. On successful parse, its AST validator now counts only composite nodes (arrays, procedures, dictionaries) and asserts that the materialized composite nesting does not exceed the configured parser depth limit. Atom children do not increase composite depth.

This adds a semantic postcondition to the existing fuzz target rather than adding another fuzz entry point or test file. It covers successful parses assembled from both ordinary delimiter tokens and synthetic Binary Object Sequence payload graphs.

## Verification boundary

Code and documentation are committed, but no Go execution is claimed. Parser unit tests, fuzz execution, and Lexer / Parser coverprofiles remain pending. The 100% statement-coverage target remains unmeasured and unaccepted.
