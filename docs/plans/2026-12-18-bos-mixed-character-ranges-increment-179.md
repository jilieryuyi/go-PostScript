# BOS mixed character ranges and source spans — Increment 179

Date: 2026-12-18
Branch: main

## Goal
Exercise mixed shared/overlapping and independent character-data ranges in one real BOS stream, including deliberately non-monotonic object offsets, and verify the Parser preserves source-span metadata.

| ID | Work item | Status | Acceptance |
|---|---|---|---|
| P179-01 | Audit Lexer and Parser shared-range coverage | Completed | Existing Lexer coverage found; mixed Parser integration was missing |
| P179-02 | Add non-monotonic mixed-range fixture | Completed (written) | Overlapping `wxyz`/`xy`/`yz` and independent `ab` ranges |
| P179-03 | Verify AST token kinds, values and text | Completed (written) | String, String, LiteralName, String in record order |
| P179-04 | Verify source spans | Completed (written) | All materialized children preserve BOS token start/end positions |
| P179-05 | Exercise four BOS encodings | Completed (written) | Token types 128–131 |
| P179-06 | Archive plan and update roadmap/status/log | Completed | Plan, roadmap, status, and log committed |
| P179-07 | Run gofmt and Go tests | Pending | Actual Go execution required; no unverified pass claims |

## Implementation
- Added `TestParseBOSMixedCharacterRangesAndSourceSpansEndToEnd` to `parser/parser_test.go`.
- Four records are stored in this order: String `[38,42)` → String `[39,41)` → LiteralName `[40,42)` → String `[36,38)`. Character bytes are `abwxyz`.
- This deliberately makes record order differ from character-data order and combines three overlapping views with one independent range.
- Tests token variants 128–131 and verifies node kind, token kind, value, text, and the source span copied from the enclosing BOS token.
- Reuses `bosParserObject`; no new test file and no production code changes.
- Test commit: `0bfa3ff78ec982a556a14b082bea5c22f37c3001`.

## Verification
The GitHub editing connector does not execute Go commands. gofmt, focused Parser tests, `go test ./...`, race, vet and coverage remain unexecuted; do not claim success.
