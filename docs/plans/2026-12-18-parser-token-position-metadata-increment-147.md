# Parser token position metadata — increment 147 — 2026-12-18

Branch: main

| ID | Work item | Status | Acceptance |
| --- | --- | --- | --- |
| P147-01 | Audit parser ownership of Token.Start / End | Completed | Parser has no source byte slice and cannot validate offsets against source length |
| P147-02 | Verify successful AST atom preserves Start and End | Completed | Exact lexer.Position structs survive parsing |
| P147-03 | Verify atom SyntaxError anchors at Token.Start, not End | Completed | Malformed payload error position equals Start |
| P147-04 | Verify failure cursor and cached error remain stable | Completed | Cursor remains on malformed atom and repeated Parse returns same error |
| P147-05 | Reuse parser/parser_test.go and archive incremental docs | In progress | No new test files or production changes |
| P147-06 | Run gofmt, focused tests, full suite, race/vet, coverage | Pending | Record only actual command outcomes |

## Design boundary

A Parser receives a token slice and does not retain the original source bytes. It therefore cannot determine whether a token offset is within the original source or whether a manually supplied span is lexically valid. Those invariants belong to the Lexer/source producer. Parser responsibilities are to preserve token metadata unchanged in successful AST atoms and to anchor token-local syntax errors at Token.Start.

## Implementation

Added TestParsePreservesAtomSourcePositions to assert exact Start / End preservation and source/value retention for a successful atom. Added TestParseAtomPositionErrorUsesStartAndKeepsCursor to assert malformed atom payload errors point to Start rather than End, leave the cursor on the failing token, and return the same cached error on repeated Parse.

Tests are colocated in parser/parser_test.go. No production changes and no new test files.

## Verification

gofmt and Go test commands have not been executed in this environment. CI Runner failures without usable step logs do not prove a source test failure. Lexer / Parser 100.0% statement coverage remains unmeasured and unaccepted.
